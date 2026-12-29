package ssodemo

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-boilerplate/infrastructure/sso/ssotest"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestContohRute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const berizin, tanpaIzin = "id-berizin", "id-tanpa-izin"
	r := gin.New()
	Register(r.Group("/sso"), ssotest.New(map[string][]string{berizin: {PermissionView}}))

	get := func(path, header string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w := get("/sso/me", ssotest.Token(tanpaIzin))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), tanpaIzin)

	assert.Equal(t, http.StatusUnauthorized, get("/sso/me", "").Code)
	assert.Equal(t, http.StatusUnauthorized, get("/sso/contoh", "Bearer sembarang").Code)
	assert.Equal(t, http.StatusForbidden, get("/sso/contoh", ssotest.Token(tanpaIzin)).Code)
	assert.Equal(t, http.StatusOK, get("/sso/contoh", ssotest.Token(berizin)).Code)
}
