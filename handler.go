package ginutil

import (
	"context"

	"github.com/gin-gonic/gin"
)

type CustomReplyer interface {
	Handle(c *gin.Context)
}

type Handler[Req, Reply any] func(ctx context.Context, req Req) (Reply, error)

type Reply func(c *gin.Context, err error, v any)

type key string

const (
	ContextKey = key("context")
)

func Handle[A, B any](reply Reply, handler Handler[*A, B]) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req A
		if err := ShouldBind(c, &req); err != nil {
			reply(c, err, nil)
			return
		}

		ctx := context.WithValue(c.Request.Context(), ContextKey, c)
		result, err := handler(ctx, &req)
		if err != nil {
			reply(c, err, result)
			return
		}

		if v, ok := any(result).(CustomReplyer); ok {
			v.Handle(c)
			return
		}
		reply(c, nil, result)
	}
}

func Context(ctx context.Context) *gin.Context {
	v, ok := ctx.Value(ContextKey).(*gin.Context)
	if !ok {
		return nil
	}
	return v
}
