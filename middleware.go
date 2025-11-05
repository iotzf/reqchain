package reqchain

import (
	"context"
	"net/http"
)

type HandlerFunc func(ctx context.Context, req *http.Request) (*http.Response, error)

type Middleware func(next HandlerFunc) HandlerFunc

func Chain(final HandlerFunc, mws ...Middleware) HandlerFunc {
	for i := len(mws) - 1; i >= 0; i-- {
		final = mws[i](final)
	}
	return final
}
