package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	gojwt "github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/jwt"
)

// serve runs one request through the given middleware and returns the status code.
func serve(h []gin.HandlerFunc, header, ip string) int {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", append(h, func(c *gin.Context) { c.Status(http.StatusOK) })...)
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", header)
	req.RemoteAddr = ip + ":1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

// sign builds a token with a chosen method, key and expiry.
func sign(t *testing.T, m gojwt.SigningMethod, key any, exp time.Duration) string {
	t.Helper()
	s, err := gojwt.NewWithClaims(m, jwt.Claims{Username: "budi", RegisteredClaims: gojwt.RegisteredClaims{
		ExpiresAt: gojwt.NewNumericDate(time.Now().Add(exp)),
	}}).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAuthRejectsBadTokens(t *testing.T) {
	t.Setenv("JWT_KEY", "test-key")
	key := []byte("test-key")
	for name, tc := range map[string]struct {
		header string
		want   int
	}{
		"valid":     {"Bearer " + sign(t, gojwt.SigningMethodHS256, key, time.Hour), http.StatusOK},
		"missing":   {"", http.StatusUnauthorized},
		"no scheme": {sign(t, gojwt.SigningMethodHS256, key, time.Hour), http.StatusUnauthorized},
		"expired":   {"Bearer " + sign(t, gojwt.SigningMethodHS256, key, -time.Hour), http.StatusUnauthorized},
		"wrong key": {"Bearer " + sign(t, gojwt.SigningMethodHS256, []byte("lain"), time.Hour), http.StatusUnauthorized},
		"unsigned":  {"Bearer " + sign(t, gojwt.SigningMethodNone, gojwt.UnsafeAllowNoneSignatureType, time.Hour), http.StatusUnauthorized},
	} {
		if got := serve([]gin.HandlerFunc{Auth()}, tc.header, "1.1.1.1"); got != tc.want {
			t.Errorf("%s: got %d, want %d", name, got, tc.want)
		}
	}
}

func TestMissingKeyNeverAcceptsTokens(t *testing.T) {
	t.Setenv("JWT_KEY", "")
	if _, err := jwt.GenerateToken("budi"); err == nil {
		t.Error("a token was signed without a key")
	}
	if got := serve([]gin.HandlerFunc{Auth()}, "Bearer "+sign(t, gojwt.SigningMethodHS256, []byte(""), time.Hour), "1.1.1.1"); got != http.StatusUnauthorized {
		t.Errorf("token signed with an empty key: got %d", got)
	}
}

func TestRequireRole(t *testing.T) {
	check := func(role model.UserRole, err error) int {
		find := func(string) (*model.User, error) { return &model.User{Role: role}, err }
		return serve([]gin.HandlerFunc{RequireRole(model.RoleOwner, find)}, "", "1.1.1.1")
	}
	for role, want := range map[model.UserRole]int{"owner": http.StatusOK, "agent": http.StatusForbidden, "user": http.StatusForbidden} {
		if got := check(role, nil); got != want {
			t.Errorf("%s: got %d, want %d", role, got, want)
		}
	}
	if got := check("owner", gorm.ErrRecordNotFound); got != http.StatusUnauthorized {
		t.Errorf("deleted account: got %d", got)
	}
	if got := check("owner", errors.New("connection lost")); got != http.StatusInternalServerError {
		t.Errorf("database error: got %d", got)
	}
}

func TestRateLimitCountsPerIP(t *testing.T) {
	limit := []gin.HandlerFunc{RateLimit(2)}
	for i, want := range []int{http.StatusOK, http.StatusOK, http.StatusTooManyRequests} {
		if got := serve(limit, "", "1.1.1.1"); got != want {
			t.Errorf("request %d: got %d, want %d", i+1, got, want)
		}
	}
	if got := serve(limit, "", "2.2.2.2"); got != http.StatusOK {
		t.Errorf("another IP must not be limited, got %d", got)
	}
}
