package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"sync"
)

// Global variables for tribe and service names
var (
	GlobalTribe   = "GIN"
	GlobalService = "API"
	once          sync.Once
)

// Error registry for storing error codes and their details
var errorRegistry map[string]StdErrCodeDetail

// ResponseErrorObject represents an error response
// It contains the error code, info, and any additional details.
type ResponseErrorObject struct {
	Code    string                      `json:"code,omitempty"`
	Info    string                      `json:"info"`
	Details []ResponseErrorDetailObject `json:"details"`
}

// ResponseErrorDetailObject represents a detailed error response
// It contains information about the specific error that occurred.
type ResponseErrorDetailObject struct {
	Target      string `json:"target"`      // The target of the error
	Reason      string `json:"reason"`      // The reason for the error
	Description string `json:"description"` // A description of the error
}

// NewResponseErrorObject creates a new ResponseErrorObject
// It initializes the error code, info, and details.
func NewResponseErrorObject(code, info string, details ...ResponseErrorDetailObject) *ResponseErrorObject {
	if len(details) == 0 {
		details = make([]ResponseErrorDetailObject, 0)
	}
	return &ResponseErrorObject{
		Code:    code,
		Info:    info,
		Details: details,
	}
}

// InitTribeAndServiceName initializes the global tribe and service names.
// Sync once to ensure it's only set once.
func InitTribeAndServiceName(tribe, service string) {
	once.Do(func() {
		GlobalTribe = tribe
		GlobalService = service
	})
}

// StdErrCode represents a standard error code with its details.
type StdErrCode struct {
	error
	errorDetail *StdErrCodeDetail
	Code        string
}

// StdErrCodeDetail contains details about a specific error code.
type StdErrCodeDetail struct {
	Message     string `json:"message"`
	Info        string `json:"info"`
	ArgsMessage any    `json:"args"`
	HTTPStatus  int    `json:"http_status"`
}

// LoadErrorConfigFromFile loads error configuration from a JSON file.
func LoadErrorConfigFromFile(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("failed to read error config: %v", err)
	}

	if errorRegistry == nil {
		errorRegistry = make(map[string]StdErrCodeDetail)
	}

	err = json.Unmarshal(data, &errorRegistry)
	if err != nil {
		log.Fatalf("failed to unmarshal error config: %v", err)
	}
}

// LoadErrorConfigFromStruct loads error configuration from a struct.
func LoadErrorConfigFromStruct(errors map[string]StdErrCodeDetail) {
	if len(errors) == 0 {
		log.Fatal("error config is empty")
	}

	if errorRegistry == nil {
		errorRegistry = make(map[string]StdErrCodeDetail)
	}

	maps.Copy(errorRegistry, errors)
}

// NewStdErrCode creates a new standard error code.
func NewStdErrCode(code string, err error, args ...any) error {
	if detail := GetStdErrCodeDetail(code); detail != nil {
		detail.ArgsMessage = args
		responseCode := generateResponseCode(code)
		return StdErrCode{
			error:       fmt.Errorf("%s: [%w]", detail.Message, err),
			errorDetail: detail,
			Code:        responseCode,
		}
	}
	return fmt.Errorf("unknown error code: %s", code)
}

// GetStdErrCodeDetail retrieves the details of a standard error code.
func GetStdErrCodeDetail(code string) *StdErrCodeDetail {
	if layerErrors, ok := errorRegistry[code]; ok {
		return &layerErrors
	}
	return nil
}

// ExtractStdErrorCodeHttpStatus extracts the HTTP status code from a standard error.
func ExtractStdErrorCodeHttpStatus(err error) int {
	var stdErrCode StdErrCode
	if errors.As(err, &stdErrCode) {
		return stdErrCode.errorDetail.HTTPStatus
	}
	return http.StatusInternalServerError
}

// ExtractStdErrCodeDetail extracts the details of a standard error.
func ExtractStdErrCodeDetail(err error) *StdErrCodeDetail {
	var stdErr StdErrCode

	if errors.As(err, &stdErr) {
		return stdErr.errorDetail
	}
	return &StdErrCodeDetail{
		Message:    http.StatusText(http.StatusInternalServerError),
		HTTPStatus: http.StatusInternalServerError,
	}
}

// ExtractStdErrCode extracts the error code from a standard error.
func ExtractStdErrCode(err error) string {
	var stdErr StdErrCode
	if errors.As(err, &stdErr) {
		return stdErr.Code
	}
	return fmt.Sprintf("%s-%s-%s", GlobalTribe, GlobalService, "99999999")
}

// ExtractStdErrCodeMessage extracts the error message from a standard error.
func ExtractStdErrCodeMessage(err error) string {
	var stdErr StdErrCode
	if errors.As(err, &stdErr) {
		return stdErr.errorDetail.Message
	}
	return "unknown error occurred"
}

// ExtractStdErrCodeArgumentMessage extracts the error arguments from a standard error.
func ExtractStdErrCodeArgumentMessage(err error) any {
	var stdErr StdErrCode
	if errors.As(err, &stdErr) {
		return stdErr.errorDetail.ArgsMessage
	}
	return nil
}

// generateResponseCode menghasilkan kode respons custom berdasarkan GlobalTribe, GlobalService, layerCode, dan specificCode.
// Format kode respons adalah {GlobalTribe}-{GlobalService}-{layerCode}{specificCode}.
func generateResponseCode(detailCode string) string {
	return fmt.Sprintf("%s-%s-%s", GlobalTribe, GlobalService, detailCode)
}
