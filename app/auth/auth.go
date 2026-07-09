package auth

import (
	"log"
	"net/http"
	"strings"

	jwt "github.com/golang-jwt/jwt/v5"
)

type AuthManager struct {
	Secret string
}

func NewAuthManager(secret string) *AuthManager {
	if len(secret) == 0 {
		log.Printf("%sNo SECRET_KEY provided%s\n", "\033[31m", "\033[0m")
	} else {
		log.Println("Running with secret key set")
	}

	return &AuthManager{
		Secret: secret,
	}
}

func (am *AuthManager) AuthRequest(r *http.Request) bool {
	if len(am.Secret) == 0 || strings.HasPrefix(r.RemoteAddr, "127.0.0.1:") || strings.HasPrefix(r.RemoteAddr, "[::1]") {
		return true
	}

	headers := r.Header
	auth := headers.Get("Authorization")

	if len(auth) == 0 {
		return false
	}

	scheme, token, found := strings.Cut(auth, " ")
	if !found {
		return false
	}

	// Only JWT tokens supported for now
	if scheme != "Bearer" {
		return false
	}

	jwtToken, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		return []byte(am.Secret), nil
	})

	return err == nil && jwtToken.Valid
}
