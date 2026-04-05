package service

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"room-booking/internal/repository"

	"golang.org/x/crypto/bcrypt"

	"room-booking/internal/model"
)

type UserService struct {
	DB     *repository.DB
	Secret string
}

func NewUserService(db *repository.DB, secret string) *UserService {
	return &UserService{DB: db, Secret: secret}
}

func (s *UserService) Register(ctx context.Context, email, password, role string) (*model.User, error) {
	existing, _, err := s.DB.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, model.ErrInvalidRequest("email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, model.ErrInternal("failed to hash password")
	}

	return s.DB.CreateUser(ctx, email, string(hash), role)
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
	user, hash, err := s.DB.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", model.ErrUnauthorized("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return "", model.ErrUnauthorized("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})

	return token.SignedString([]byte(s.Secret))
}

func (s *UserService) GenerateToken(userID uuid.UUID, role string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID.String(),
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	})
	return token.SignedString([]byte(s.Secret))
}
