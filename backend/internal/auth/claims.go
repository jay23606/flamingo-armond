package auth

import "github.com/golang-jwt/jwt/v5"

type supabaseClaims struct {
	jwt.RegisteredClaims
}
