package response

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	validatorPkg "github.com/trianggadios/go-gin-boilerplate/pkg/validator"
)

// Opt is a function that modifies the ResponseStd
type Opt func(std *ResponseStd)

// WithMessage sets the message field of the ResponseStd
func WithMessage(message string) Opt {
	return func(std *ResponseStd) {
		std.Message = message
	}
}

// WithData sets the data field of the ResponseStd
func WithData(data any) Opt {
	return func(std *ResponseStd) {
		std.Data = data
	}
}

// WithMetadata sets the metadata field of the ResponseStd
func WithMetadata(metadata map[string]any, fieldparam ...string) Opt {
	return func(std *ResponseStd) {
		if std.Metadata == nil {
			std.Metadata = metadata
			return
		}
		existMetadata := std.Metadata.(map[string]any)
		for k, v := range metadata {
			existMetadata[k] = v
		}
	}
}

// WithError sets the error field of the ResponseStd
// It will extract validation errors if present
// If the error is not a validation error, it will use the default error handling
func WithError(ctx context.Context, err error) Opt {
	var valid validator.ValidationErrors
	var stdErrCode StdErrCode
	return func(std *ResponseStd) {
		switch {
		case errors.As(err, &stdErrCode):
			std.httpStatusCode = stdErrCode.errorDetail.HTTPStatus
			std.Message = stdErrCode.errorDetail.Message
			errorObj := NewResponseErrorObject(stdErrCode.Code, stdErrCode.errorDetail.Message)
			if errors.As(stdErrCode.error, new(*json.UnmarshalTypeError)) || errors.As(stdErrCode.error, new(*json.SyntaxError)) {
				errorObj.Details = NewJsonError(stdErrCode.error)
				std.Error = errorObj
				return
			}
			if errors.As(errors.Unwrap(stdErrCode.error), &valid) {
				errorObj.Details = append(errorObj.Details, NewValidationErrorMessages(ctx, valid)...)
				std.Error = errorObj
				return
			}
			std.Error = errorObj
			return
		default:
			errorObj := NewResponseErrorObject(fmt.Sprintf("%s-%s-%s", GlobalTribe, GlobalService, "999999"), "unknown error occurred")
			if errors.As(stdErrCode.error, new(*json.UnmarshalTypeError)) || errors.As(stdErrCode.error, new(*json.SyntaxError)) {
				errorObj.Details = NewJsonError(err)
				std.Error = errorObj
				return
			}
			if errors.As(err, &valid) {
				errorObj.Details = append(errorObj.Details, NewValidationErrorMessages(ctx, valid)...)
				std.Error = errorObj
				return
			}
			std.Error = errorObj
			return
		}
	}
}

// WithCustomError sets the custom error fields of the ResponseStd
func WithCustomError(code string, message string, status int, details ...ResponseErrorDetailObject) Opt {
	return func(std *ResponseStd) {
		std.Error = NewResponseErrorObject(code, message, details...)
	}
}

// WithHttpStatusCode sets the standard http code into fields of the ResponseStd
func WithHttpStatusCode(httpStatusCode int) Opt {
	return func(std *ResponseStd) {
		std.httpStatusCode = httpStatusCode
	}
}

// NewErrorMessages return ready to display error validations.
func NewValidationErrorMessages(ctx context.Context, validations validator.ValidationErrors, locale ...string) []ResponseErrorDetailObject {
	var validErr []ResponseErrorDetailObject
	for _, valid := range validations {
		message := valid.Error()
		tr := validatorPkg.GetTranslatorFromCtx(ctx)
		if tr != nil {
			message = valid.Translate(tr)
		}
		validErr = append(validErr, ResponseErrorDetailObject{
			Target:      valid.Field(),
			Reason:      valid.Tag(),
			Description: message,
		})
	}
	return validErr
}

// NewJsonError creates a list of JSON error details from a JSON error
func NewJsonError(err error) []ResponseErrorDetailObject {
	var validErr []ResponseErrorDetailObject

	// Handle UnmarshalTypeError
	if ute := new(json.UnmarshalTypeError); errors.As(err, &ute) {
		msg := fmt.Sprintf("expected %s, but got %s", ute.Type.String(), ute.Value)
		validErr = append(validErr, ResponseErrorDetailObject{
			Target:      ute.Field,
			Reason:      "type data mismatch",
			Description: msg,
		})
	}

	// Handle SyntaxError
	if se := new(json.SyntaxError); errors.As(err, &se) {
		msg := fmt.Sprintf("syntax error at offset %d", se.Offset)
		validErr = append(validErr, ResponseErrorDetailObject{
			Target:      "json",
			Reason:      "syntax error",
			Description: msg,
		})
	}

	return validErr
}
