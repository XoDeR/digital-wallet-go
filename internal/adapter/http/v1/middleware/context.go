package middleware

import "context"

func contextWithValue(ctx context.Context, key any, value any) context.Context {
	return context.WithValue(ctx, key, value)
}
