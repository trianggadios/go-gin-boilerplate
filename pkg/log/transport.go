package log

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	jsoniter "github.com/json-iterator/go"
	"golang.org/x/exp/slices"
)

const (
	defaultMaxMemory      = 32 << 20 // 32 MB
	logType               = "http_client_request"
	logGroup              = "http_client"
	defaultMaxLogBodySize = 128 * 1024 // 128 KB
)

var defaultTransformHeaderValueByKey = []string{
	"Authorization",
	"Token",
	"X-Token",
	"X-Auth-Token",
	"X-Api-Key",
	"X-Api-Token",
	"X-Access-Token",
	"X-Client-Token",
	"ApiKey",
}

// Transport implements http.RoundTripper. When set as Transport of http.Client, it executes HTTP requests with logging.
// No field is mandatory.
type Transport struct {
	Transport                 http.RoundTripper
	MaxLoadBodySize           int // in bytes (0 = no limit, not recommended)
	TransformHeaderValueByKey []string
}

// DefaultTransport logging transport that wraps http.DefaultTransport.
var DefaultTransport = &Transport{
	Transport:                 http.DefaultTransport,
	MaxLoadBodySize:           defaultMaxLogBodySize,
	TransformHeaderValueByKey: defaultTransformHeaderValueByKey,
}

// RoundTrip is the core part of this module and implements http.RoundTripper.
// Executes HTTP request with request/response logging.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {

	var resBody []byte
	var logFields = []Log{
		String("url", req.URL.String()),
		String("method", req.Method),
		Any("request_header", parseHeader(req.Header, defaultTransformHeaderValueByKey)),
	}

	lw := FromCtx(req.Context())

	// Read and clone the request body
	var originalBody []byte
	if req.Body != nil {
		originalBody, err := io.ReadAll(req.Body)
		if err != nil {
			logFields = append(logFields, String("logging_request_error", err.Error()))
		} else {
			// Reset the request body for further reading
			req.Body = io.NopCloser(bytes.NewBuffer(originalBody))
		}
	}

	// Parse form data if applicable
	logFields = append(logFields,
		Any("request", safeBodyForRequestLogging(req, originalBody, t.MaxLoadBodySize)))

	// Send the request and get response
	resp, err := t.transport().RoundTrip(req)

	if err != nil {
		lw.With(String("log_type", logType)).Group(logGroup, logFields...).Err("http client request error", Error(err))
		return resp, err
	}

	if resp != nil {
		if resp.Body != nil {
			// Read response body
			resBody, err = io.ReadAll(resp.Body)
			if err != nil {
				logFields = append(logFields, String("logging_response_error", err.Error()))
			} else {
				// Reset the response body for further reading
				resp.Body = io.NopCloser(bytes.NewBuffer(resBody))
			}
		}

		// Append response details to log fields
		logFields = append(logFields,
			Num("status_code", resp.StatusCode),
			Any("response", safeBodyForResponseLogging(resBody, t.MaxLoadBodySize)),
			Any("response_header", parseHeader(resp.Header, defaultTransformHeaderValueByKey)))

		if resp.StatusCode >= 500 {
			// error log
			lw.With(String("log_type", logType)).
				Group(logGroup, logFields...).
				Err("http client response status internal server error")
		} else if resp.StatusCode >= 400 {
			// warning log
			lw.With(String("log_type", logType)).
				Group(logGroup, logFields...).
				Wrn("http client response status code error")
		} else {
			// info log
			lw.With(String("log_type", logType)).
				Group(logGroup, logFields...).
				Inf("request/response http client request")
		}
	}

	return resp, nil
}

func (t *Transport) transport() http.RoundTripper {
	if t.Transport != nil {
		return t.Transport
	}

	return http.DefaultTransport
}

func cloneRequest(r *http.Request) *http.Request {
	r2 := new(http.Request)
	*r2 = *r
	r2.Header = r.Header.Clone()
	return r2
}

func parseHeader(r http.Header, transformValueByKey []string) map[string]any {
	var headers = make(map[string]any, len(r))
	for k, _ := range r {
		if slices.Contains(transformValueByKey, k) {
			headers[k] = "****************"
		} else {
			headers[k] = r.Get(k)
		}
	}
	return headers
}

func parseForm(r *http.Request) error {
	if r.Form == nil {
		if strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
			return r.ParseMultipartForm(defaultMaxMemory)

		} else {
			return r.ParseForm()
		}
	}
	return nil
}

func parseFormValues(formValues url.Values) map[string]any {
	var values = make(map[string]any, len(formValues))
	for k, v := range formValues {
		if len(v) > 0 {
			if json.Valid([]byte(v[0])) {
				var obj map[string]any
				if err := jsoniter.UnmarshalFromString(v[0], &obj); err != nil {
					values[k] = v[0]
				} else {
					values[k] = obj
				}
			} else {
				values[k] = v[0]
			}
		} else {
			values[k] = ""
		}
	}

	return values
}

func isBinaryContent(contentType string) bool {
	binaryTypes := []string{
		"application/octet-stream",
		"image/",
		"video/",
		"audio/",
	}
	for _, b := range binaryTypes {
		if strings.HasPrefix(contentType, b) {
			return true
		}
	}
	return false
}

func safeBodyForRequestLogging(req *http.Request, body []byte, maxLogBodySize int) any {

	// Check if the request is nil
	// This is a safeguard, as the request should not be nil in normal operation.
	if req == nil {
		return map[string]any{
			"truncate_log": "request is nil",
		}
	}

	// Skip binary content types (file uploads, etc.)
	if isBinaryContent(req.Header.Get("Content-Type")) {
		return map[string]any{
			"truncate_log": "binary content, not logged",
			"max_allowed":  maxLogBodySize,
		}
	}

	if strings.Contains(req.Header.Get("Content-Type"), "multipart/form-data") ||
		strings.Contains(req.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {

		// Clone the request
		nReq := cloneRequest(req)
		nReq.Body = io.NopCloser(bytes.NewBuffer(body))

		// Parse form and handle errors
		if err := parseForm(nReq); err != nil {
			return map[string]any{
				"truncate_log":       "failed to parse form log data",
				"truncate_log_error": err.Error(),
			}
		}

		parseFormData := parseFormValues(nReq.Form)

		jsonBytes, err := json.Marshal(parseFormData)
		if err != nil {
			return map[string]any{
				"truncate_log":       "failed to marshal log data",
				"truncate_log_error": err.Error(),
			}
		}

		if len(jsonBytes) > 0 && len(parseFormData) > 0 {
			if maxLogBodySize > 0 {
				if len(jsonBytes) <= maxLogBodySize {
					return json.RawMessage(jsonBytes)
				}

				// Instead of truncating raw JSON bytes (unsafe), just indicate skipped log
				return map[string]any{
					"truncate_log": "body too large, skipped logging",
					"body_size":    len(jsonBytes),
					"max_allowed":  maxLogBodySize,
				}
			} else {
				// If no size limit, return the raw JSON
				return json.RawMessage(jsonBytes)
			}
		}
	}

	if strings.Contains(req.Header.Get("Content-Type"), "application/json") {
		if len(body) > 0 {
			// If JSON and valid, log as JSON (only if within size limit)
			if json.Valid(body) {
				if maxLogBodySize > 0 {
					if len(body) <= maxLogBodySize {
						return json.RawMessage(body)
					}
					return map[string]any{
						"truncate_log": "body too large, skipped logging",
						"body_size":    len(body),
						"max_allowed":  maxLogBodySize,
					}
				} else {
					// If no size limit, return the raw JSON
					return json.RawMessage(body)
				}
			}
		}
	}

	// For other content types, set empty map
	return make(map[string]any)
}

func safeBodyForResponseLogging(body []byte, maxLogBodySize int) any {
	// Only content type json is logged
	// Check if the response body is not nil
	if len(body) > 0 {
		// If JSON and valid, log as JSON (only if within size limit)
		if json.Valid(body) {
			if maxLogBodySize > 0 {
				if len(body) <= maxLogBodySize {
					return json.RawMessage(body)
				}
				return map[string]any{
					"truncate_log": "body too large, skipped logging",
					"body_size":    len(body),
					"max_allowed":  maxLogBodySize,
				}
			} else {
				// If no size limit, return the raw JSON
				return json.RawMessage(body)
			}
		}
	}
	// For other content types, set empty map
	// This is a safeguard, as the response should not be nil in normal operation.
	return make(map[string]any)
}
