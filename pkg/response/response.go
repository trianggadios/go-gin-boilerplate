package response

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ResponseStd represents a standard response structure
// It contains the standard message, data, and any error or metadata information.
type ResponseStd struct {
	Message        string `json:"message"`
	Data           any    `json:"data"`
	Error          any    `json:"error,omitempty"`
	Metadata       any    `json:"metadata,omitempty"`
	ctx            context.Context
	httpStatusCode int //  statusCode placeholder to holds status code that may be set from WithErr.
}

// NewResponseStd creates a new ResponseStd
// It initializes the standard message and any error or metadata information.
func NewResponseStd(ctx context.Context, opts ...Opt) *ResponseStd {
	std := &ResponseStd{}
	for _, opt := range opts {
		opt(std)
	}
	return std
}

func Success(c *gin.Context, opts ...Opt) {
	resp := ResponseStd{
		Message: "operasi berhasil dieksekusi.",
		Metadata: map[string]any{
			"requestId": c.Request.Header.Get("X-Request-ID"),
			"timestamp": time.Now().Format("2006-01-02 15:04:05"),
		},
		ctx:            c.Request.Context(),
		httpStatusCode: http.StatusOK,
	}
	for _, fn := range opts {
		if nil != fn {
			fn(&resp)
		}
	}
	c.JSON(resp.httpStatusCode, resp)
}

func Error(c *gin.Context, opts ...Opt) {
	resp := ResponseStd{
		Message: "terjadi kesalahan, silahkan coba kembali.",
		Metadata: map[string]any{
			"requestId": c.Request.Header.Get("X-Request-ID"),
			"timestamp": time.Now().Format("2006-01-02 15:04:05"),
		},
		ctx:            c.Request.Context(),
		httpStatusCode: http.StatusInternalServerError,
	}
	for _, fn := range opts {
		if nil != fn {
			fn(&resp)
		}
	}
	c.JSON(resp.httpStatusCode, resp)
}
