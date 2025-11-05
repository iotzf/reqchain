package main

import (
	"context"
	"net/http"

	"github.com/iotzf/reqchain"
)

type HttpClient struct {
	handler reqchain.HandlerFunc
}

func New(middlewares ...reqchain.Middleware) *HttpClient {
	base := func(ctx context.Context, req *http.Request) (*http.Response, error) {
		return http.DefaultClient.Do(req.WithContext(ctx))
	}
	return &HttpClient{
		handler: reqchain.Chain(base, middlewares...),
	}
}

func (c *HttpClient) Do(req *http.Request) (*http.Response, error) {
	return c.handler(req.Context(), req)
}

func (c *HttpClient) Get(url string) (*http.Response, error) {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	return c.Do(req)
}
