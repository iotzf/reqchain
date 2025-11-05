package main

import (
	"log"

	"github.com/iotzf/reqchain/examples/middlewares"
)

func main() {
	client := New(
		middlewares.LoggerMiddleware(),
		middlewares.LoggerMiddleware2(),
		middlewares.HeaderMiddleware(map[string]string{"X-App": "MyService"}),
		middlewares.RetryMiddleware(3),
	)

	resp, err := client.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		log.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	log.Println("Status:", resp.Status)
}
