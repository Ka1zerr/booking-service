package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"room-booking/internal/model"
)

var (
	AdminUserID = uuid.MustParse("550e8400-e29b-41d4-a716-446655440001")
	UserUserID  = uuid.MustParse("550e8400-e29b-41d4-a716-446655440002")
)

type AuthService struct {
	Secret string
}

func NewAuthService(secret string) *AuthService {
	return &AuthService{Secret: secret}
}

func (s *AuthService) DummyLogin(role string) (string, error) {
	if role != "admin" && role != "user" {
		return "", model.ErrInvalidRequest("role must be 'admin' or 'user'")
	}

	var userID uuid.UUID
	if role == "admin" {
		userID = AdminUserID
	} else {
		userID = UserUserID
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID.String(),
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})

	return token.SignedString([]byte(s.Secret))
}
