package provider

import (
	"context"
	"verdict/internal/model"
)

// Provider runs inference using Verdict's request and response types.
type Provider interface {
	// Complete runs inference and honors cancellation and deadlines from ctx.
	Complete(ctx context.Context, req model.Request) (model.Response, error)
}
