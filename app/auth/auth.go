package auth

import (
	"fmt"
	"net/http"
	"strings"
)

type AuthManager struct {
	Secret string
}

func NewAuthManager(secret string) *AuthManager {
	return &AuthManager{
		Secret: secret,
	}
}

func (am *AuthManager) AuthRequest(headers http.Header) bool {
	if len(am.Secret) == 0 {
		return true
	}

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

	// Process the token
	fmt.Printf("token: %s\n", token)

	return true
}
