package provider

import (
	"context"

	"verdict/internal/model"
)

// MockProvider returns a configured response or error without calling a model.
type MockProvider struct {
	Response model.Response
	Err      error
}

var _ Provider = MockProvider{}

// Complete checks the context before returning the configured result.
func (m MockProvider) Complete(ctx context.Context, _ model.Request) (model.Response, error) {
	if err := ctx.Err(); err != nil {
		return model.Response{}, err
	}
	if m.Err != nil {
		return model.Response{}, m.Err
	}
	return m.Response, nil
}
