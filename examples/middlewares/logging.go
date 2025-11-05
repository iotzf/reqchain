package middlewares

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/iotzf/reqchain"
)

func LoggerMiddleware() reqchain.Middleware {
	return func(next reqchain.HandlerFunc) reqchain.HandlerFunc {
		return func(ctx context.Context, req *http.Request) (*http.Response, error) {
			start := time.Now()
			log.Printf("[REQ 1] %s %s", req.Method, req.URL)
			resp, err := next(ctx, req)
			if resp != nil {
				log.Printf("[RESP 1] %s %s (%v)", req.Method, req.URL, time.Since(start))
			} else {
				log.Printf("[ERROR 1] %s %s: %v", req.Method, req.URL, err)
			}
			return resp, err
		}
	}
}

func LoggerMiddleware2() reqchain.Middleware {
	return func(next reqchain.HandlerFunc) reqchain.HandlerFunc {
		return func(ctx context.Context, req *http.Request) (*http.Response, error) {
			start := time.Now()
			log.Printf("[REQ 2] %s %s", req.Method, req.URL)
			resp, err := next(ctx, req)
			if resp != nil {
				log.Printf("[RESP 2] %s %s (%v)", req.Method, req.URL, time.Since(start))
			} else {
				log.Printf("[ERROR 2] %s %s: %v", req.Method, req.URL, err)
			}
			return resp, err
		}
	}
}
