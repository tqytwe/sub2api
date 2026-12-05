package middleware

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RejectRequestBodyReadError terminates an early body read after the client
// disconnects. Read deadlines go through the regular 408 response path.
func RejectRequestBodyReadError(c *gin.Context, err error) bool {
	if err == nil || c == nil || c.Request == nil || c.Request.Context().Err() == nil || httputil.IsRequestBodyReadTimeout(err) {
		return false
	}
	if !c.Writer.Written() {
		c.Status(httputil.StatusClientClosedRequest)
	}
	c.Abort()
	return true
}

// AbortWithRequestBodyReadFailure writes the shared response for a failed body
// read in middleware that inspects the body before the handler. It applies the
// same classification, client message, protocol-shaped error body and
// payload-free diagnostics as the gateway handlers, so a body read in
// middleware fails exactly as it would in the handler.
func AbortWithRequestBodyReadFailure(c *gin.Context, component string, err error) {
	failure := httputil.DescribeRequestBodyReadFailure(c.Request, err)
	if failure.Kind != httputil.RequestBodyReadErrorMaxBytes {
		logRequestBodyReadFailure(c, component, failure)
	}
	writeGatewayInvalidRequest(c, failure.Status, failure.ClientMessage())
	c.Abort()
}

func logRequestBodyReadFailure(c *gin.Context, component string, failure httputil.RequestBodyReadFailure) {
	fields := append([]zap.Field{zap.String("component", component)}, failure.LogFields()...)
	logger.FromContext(c.Request.Context()).Warn("read request body failed", fields...)
}
