package helper

import (
	"context"

	"github.com/trianggadios/go-gin-boilerplate/pkg/log"
)

const (
	LogTypeError         = "log_error"
	LogTypeInformational = "log_informational"
)

type (
	ErrorLogOptions func(*ErrorLogConfig)

	ErrorLogConfig struct {
		CallerSkip int
		Depth      log.Depth
	}

	ErrorLog struct {
		Error      string        `json:"message"`
		StackTrace []stackTrace  `json:"stack_trace"`
		Detail     []ErrorDetail `json:"details"`
	}

	ErrorDetail struct {
		Param       string `json:"param"`
		Description string `json:"description"`
	}

	stackTrace struct {
		File     string `json:"file"`
		Function string `json:"function"`
		Line     int    `json:"line"`
	}
)

func WithCallerSkip(skip int) ErrorLogOptions {
	return func(cfg *ErrorLogConfig) { cfg.CallerSkip = skip }
}

func WithDepth(depth log.Depth) ErrorLogOptions {
	return func(cfg *ErrorLogConfig) { cfg.Depth = depth }
}

func defaultErrorLogCfg() ErrorLogConfig {
	return ErrorLogConfig{
		CallerSkip: 2,
		Depth:      log.First,
	}
}

func BuildErrorLog(err error, opts ...ErrorLogOptions) *ErrorLog {
	cfg := defaultErrorLogCfg()
	for _, fn := range opts {
		if nil != fn {
			fn(&cfg)
		}
	}

	stack := log.Capture(cfg.CallerSkip, cfg.Depth)
	defer stack.Free()

	var trace []stackTrace
	if stack.Count() > 1 {
		for frame, more := stack.Next(); more; frame, more = stack.Next() {
			trace = append(trace, stackTrace{
				File:     frame.File,
				Function: frame.Function,
				Line:     frame.Line,
			})
		}
	} else {
		frame, _ := stack.Next()
		trace = append(trace, stackTrace{
			File:     frame.File,
			Function: frame.Function,
			Line:     frame.Line,
		})
	}

	return &ErrorLog{
		Error:      safeErrorString(err),
		StackTrace: trace,
		Detail:     make([]ErrorDetail, 0),
	}

}

func BuildErrorLogWithDetails(err error, detailErrors []ErrorDetail, opts ...ErrorLogOptions) *ErrorLog {
	cfg := defaultErrorLogCfg()
	for _, fn := range opts {
		if nil != fn {
			fn(&cfg)
		}
	}

	stack := log.Capture(cfg.CallerSkip, cfg.Depth)
	defer stack.Free()

	var trace []stackTrace
	if stack.Count() > 1 {
		for frame, more := stack.Next(); more; frame, more = stack.Next() {
			trace = append(trace, stackTrace{
				File:     frame.File,
				Function: frame.Function,
				Line:     frame.Line,
			})
		}
	} else {
		frame, _ := stack.Next()
		trace = append(trace, stackTrace{
			File:     frame.File,
			Function: frame.Function,
			Line:     frame.Line,
		})
	}

	details := make([]ErrorDetail, len(detailErrors))

	for i, detail := range detailErrors {
		details[i] = ErrorDetail{
			Param:       detail.Param,
			Description: detail.Description,
		}
	}

	return &ErrorLog{
		Error:      err.Error(),
		StackTrace: trace,
		Detail:     details,
	}
}

func safeErrorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func ConstructLogError(ctx context.Context, err error, opt ...ErrorLogOptions) log.Logger {
	return log.FromCtx(ctx).With(log.String("log_type", LogTypeError), log.Any("error", BuildErrorLog(err, opt...)))
}

func ConstructLogErrorWithDetails(ctx context.Context, err error, args []ErrorDetail, opt ...ErrorLogOptions) log.Logger {
	return log.FromCtx(ctx).With(log.String("log_type", LogTypeError), log.Any("error", BuildErrorLogWithDetails(err, args, opt...)))
}

func ConstructLogInformation(ctx context.Context) log.Logger {
	return log.FromCtx(ctx).With(log.String("log_type", LogTypeInformational))
}
