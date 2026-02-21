package tenant

import (
	"context"

	"github.com/google/uuid"
)

type ctxKey struct{}

func WithTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, tenantID)
}

func FromContext(ctx context.Context) (uuid.UUID, bool) {
	tenantID, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	return tenantID, ok
}

func MustFromContext(ctx context.Context) uuid.UUID {
	tenantID, ok := FromContext(ctx)
	if !ok {
		panic("tenant ID not found in context")
	}
	return tenantID
}
