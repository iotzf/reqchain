package middlewares

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/iotzf/reqchain"
)

func RetryMiddleware(maxRetries int) reqchain.Middleware {
	return func(next reqchain.HandlerFunc) reqchain.HandlerFunc {
		return func(ctx context.Context, req *http.Request) (*http.Response, error) {
			var resp *http.Response
			var err error
			for i := 0; i < maxRetries; i++ {
				resp, err = next(ctx, req)
				if err == nil && resp.StatusCode < 500 {
					return resp, nil
				}
				// 简单退避策略
				time.Sleep(time.Duration(i+1) * 200 * time.Millisecond)
			}
			if err == nil {
				err = errors.New("max retries reached")
			}
			return resp, err
		}
	}
}
