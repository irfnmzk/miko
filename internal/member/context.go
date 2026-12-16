package member

import (
	"context"

	"github.com/irfnmzk/miko/internal/store"
)

type currentKey struct{}

func WithCurrent(ctx context.Context, current store.Member) context.Context {
	return context.WithValue(ctx, currentKey{}, current)
}

func Current(ctx context.Context) (store.Member, bool) {
	current, found := ctx.Value(currentKey{}).(store.Member)
	return current, found
}

func CurrentID(ctx context.Context) string {
	current, _ := Current(ctx)
	return current.ID
}
