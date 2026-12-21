package auth

import "context"

type AuthUser struct {
	Sub string
}

type contextKey struct{}

func withUser(ctx context.Context, u *AuthUser) context.Context {
	return context.WithValue(ctx, contextKey{}, u)
}

func UserFrom(ctx context.Context) *AuthUser {
	u, _ := ctx.Value(contextKey{}).(*AuthUser)
	return u
}

func ContextWithUser(ctx context.Context, u *AuthUser) context.Context {
	return withUser(ctx, u)
}
