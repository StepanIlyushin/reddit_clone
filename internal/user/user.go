package user

import (
	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin,omitempty"`
}

type SessionClaims struct {
	User User `json:"user"`
	jwt.RegisteredClaims
}
