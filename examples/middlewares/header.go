package middlewares

import (
	"context"
	"net/http"

	"github.com/iotzf/reqchain"
)

func HeaderMiddleware(headers map[string]string) reqchain.Middleware {
	return func(next reqchain.HandlerFunc) reqchain.HandlerFunc {
		return func(ctx context.Context, req *http.Request) (*http.Response, error) {
			for k, v := range headers {
				req.Header.Set(k, v)
			}
			return next(ctx, req)
		}
	}
}
