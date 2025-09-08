package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/trianggadios/go-gin-boilerplate/pkg/log"

	"github.com/gin-gonic/gin"
)

type contextKey string

const durationReqKey contextKey = "durationReq"

type LogMiddlewareConfig struct {
	TransformFields []string
	Logger          log.Logger
}

// Logger log incoming request and outcome response on each route.
func Logger(cfg LogMiddlewareConfig) gin.HandlerFunc {
	return BodyDumpWithConfig(BodyDumpConfig{
		Skipper: func(c *gin.Context) bool {
			if strings.Contains(c.Request.URL.Path, "swagger") {
				return true
			}
			if strings.Contains(c.Request.URL.Path, "ping") {
				return true
			}
			return false
		},
		Handler: cfg.logger,
	})
}

func (r *LogMiddlewareConfig) logger(c *gin.Context, req []byte, res []byte) {
	// Extract response status code
	statusCode := c.Writer.Status()

	// Since both request and response already marshalled,
	//  we need to bring it back to object so that it can be properly
	//  logged
	var reqLog, resLog map[string]any
	_ = sonic.ConfigFastest.Unmarshal(req, &reqLog)
	_ = sonic.ConfigFastest.Unmarshal(res, &resLog)

	// transform logger value
	if len(r.TransformFields) > 0 {
		for k := range reqLog {
			if slices.Contains(r.TransformFields, k) {
				reqLog[k] = "****************"
			}
		}
	}

	if reqLog == nil {
		reqLog = make(map[string]any)
	}
	if resLog == nil {
		resLog = make(map[string]any)
	}
	// Grab logger from context
	wr := log.FromCtx(c.Request.Context())

	var durationLog = log.Float("duration", 2.12)
	if duration, ok := c.Request.Context().Value(durationReqKey).(time.Time); ok {
		durationLog = log.Float("duration", time.Since(duration).Seconds())
	}
	// Decide log level based on the response status code
	switch {
	case statusCode >= 100 && statusCode <= 399:
		// Status 100 - 399 (Informational, Success, Redirection)
		wr.Inf("request/response log", log.String("log_type", "log_incoming_request"), log.Any("request", reqLog), log.Any("response", resLog), durationLog)

	case statusCode >= 400 && statusCode <= 499:
		// Status 400 - 499 (Client Errors)
		wr.Wrn("request/response log", log.String("log_type", "log_incoming_request"), log.Any("request", reqLog), log.Any("response", resLog), durationLog)

	case statusCode >= 500 && statusCode <= 599:
		// Status 500 - 599 (Server Errors)
		wr.Err("request/response log", log.String("log_type", "log_incoming_request"), log.Any("request", reqLog), log.Any("response", resLog), durationLog)
	}
}

// SetLogger put given logger to request-scoped context. This also help set
// some useful contextual data that may be help querying logs easier.
func SetLogger(cfg LogMiddlewareConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg.setLog(c, cfg.Logger)
	}
}

func (r *LogMiddlewareConfig) setLog(c *gin.Context, l log.Logger) {
	// Put logger to request context
	// use id from middleware RequestID as the stamp
	xid := c.Writer.Header().Get("X-Request-ID")
	// Capture start time for calculating request duration
	startTime := time.Now()

	// insert context data to new logger
	z := l.With(
		log.String("x-request-id", xid),
		log.String("path", c.Request.RequestURI), // request url path e.g. /api/v1
		log.String("method", c.Request.Method),   // request http method e.g. POST, GET
		log.String("ip_address", c.ClientIP()),
		log.Any("header", parseHeader(c.Request.Header, r.TransformFields)),
	)
	// grab the original request context
	ctx := c.Request.Context()
	//set start time req to context
	durationCtx := context.WithValue(ctx, durationReqKey, startTime)
	// inject logger to current request-scoped context
	newReq := c.Request.WithContext(log.WithCtx(durationCtx, z))
	// replace the request with new request that has context and logger inside
	c.Request = newReq

	c.Next()
}

func parseHeader(r http.Header, transformValueByKey []string) map[string]any {
	var headers = make(map[string]interface{}, len(r))
	for k := range r {
		if slices.Contains(transformValueByKey, k) {
			headers[k] = "****************"
		} else {
			headers[k] = r.Get(k)
		}
	}
	return headers
}
