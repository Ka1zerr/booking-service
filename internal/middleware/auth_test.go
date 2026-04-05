package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestJWTAuth_ValidToken(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()
	role := "admin"

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID.String(),
		"role":    role,
	})
	tokenStr, err := token.SignedString([]byte(secret))
	assert.NoError(t, err)

	handler := JWTAuth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid := UserIDFromCtx(r.Context())
		rl := RoleFromCtx(r.Context())
		assert.Equal(t, userID, uid)
		assert.Equal(t, role, rl)
		w.WriteHeader(200)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+tokenStr)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
}

func TestJWTAuth_MissingHeader(t *testing.T) {
	handler := JWTAuth("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach here")
	}))

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)
	assert.Equal(t, 401, w.Code)
}

func TestJWTAuth_InvalidToken(t *testing.T) {
	handler := JWTAuth("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach here")
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)
	assert.Equal(t, 401, w.Code)
}

func TestJWTAuth_WrongSecret(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": uuid.New().String(),
		"role":    "user",
	})
	tokenStr, _ := token.SignedString([]byte("secret1"))

	handler := JWTAuth("secret2")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach here")
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+tokenStr)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)
	assert.Equal(t, 401, w.Code)
}

func TestRequireRole_Allowed(t *testing.T) {
	handler := RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))

	ctx := context.WithValue(context.Background(), CtxRole, "admin")
	req := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
}

func TestRequireRole_Denied(t *testing.T) {
	handler := RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach here")
	}))

	ctx := context.WithValue(context.Background(), CtxRole, "user")
	req := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)
	assert.Equal(t, 403, w.Code)
}

func TestUserIDFromCtx(t *testing.T) {
	id := uuid.New()
	ctx := context.WithValue(context.Background(), CtxUserID, id)
	assert.Equal(t, id, UserIDFromCtx(ctx))

	// Empty context
	assert.Equal(t, uuid.Nil, UserIDFromCtx(context.Background()))
}

func TestRoleFromCtx(t *testing.T) {
	ctx := context.WithValue(context.Background(), CtxRole, "admin")
	assert.Equal(t, "admin", RoleFromCtx(ctx))

	assert.Equal(t, "", RoleFromCtx(context.Background()))
}
