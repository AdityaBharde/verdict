package main

import (
	"log"

	"verdict/internal/gateway"
	"verdict/internal/model"
	"verdict/internal/provider"
)

func main() {
	p := provider.MockProvider{
		Response: model.Response{
			ID:           "mock-completion",
			Model:        "mock",
			Content:      "Mock completion",
			FinishReason: "stop",
		},
	}
	server := gateway.NewServer("127.0.0.1:8080", p)
	log.Printf("Verdict gateway listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
