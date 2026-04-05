package service

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthService_DummyLogin_Admin(t *testing.T) {
	svc := NewAuthService("test-secret")
	token, err := svc.DummyLogin("admin")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Parse and verify
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	})
	require.NoError(t, err)
	claims := parsed.Claims.(jwt.MapClaims)
	assert.Equal(t, AdminUserID.String(), claims["user_id"])
	assert.Equal(t, "admin", claims["role"])
}

func TestAuthService_DummyLogin_User(t *testing.T) {
	svc := NewAuthService("test-secret")
	token, err := svc.DummyLogin("user")
	require.NoError(t, err)

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	})
	require.NoError(t, err)
	claims := parsed.Claims.(jwt.MapClaims)
	assert.Equal(t, UserUserID.String(), claims["user_id"])
	assert.Equal(t, "user", claims["role"])
}

func TestAuthService_DummyLogin_InvalidRole(t *testing.T) {
	svc := NewAuthService("test-secret")
	_, err := svc.DummyLogin("superadmin")
	assert.Error(t, err)
}

func TestAuthService_DummyLogin_EmptyRole(t *testing.T) {
	svc := NewAuthService("test-secret")
	_, err := svc.DummyLogin("")
	assert.Error(t, err)
}

func TestAuthService_FixedUUIDs_Stable(t *testing.T) {
	svc := NewAuthService("test-secret")

	// Multiple calls should return same UUID
	token1, _ := svc.DummyLogin("admin")
	token2, _ := svc.DummyLogin("admin")

	p1, _ := jwt.Parse(token1, func(t *jwt.Token) (interface{}, error) { return []byte("test-secret"), nil })
	p2, _ := jwt.Parse(token2, func(t *jwt.Token) (interface{}, error) { return []byte("test-secret"), nil })

	c1 := p1.Claims.(jwt.MapClaims)
	c2 := p2.Claims.(jwt.MapClaims)
	assert.Equal(t, c1["user_id"], c2["user_id"])
}
