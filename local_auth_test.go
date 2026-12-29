package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gin-boilerplate/boot"
	"gin-boilerplate/infrastructure/config"
	"gin-boilerplate/router"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// localRoutes adalah seluruh rute yang bersandar pada login lokal.
var localRoutes = []struct{ method, path string }{
	{"POST", "/api/v1/auth/register"},
	{"POST", "/api/v1/auth/login"},
	{"GET", "/api/v1/auth/profile"},
	{"PUT", "/api/v1/auth/profile"},
	{"POST", "/api/v1/auth/change-password"},
	{"GET", "/api/v1/users"},
	{"GET", "/api/v1/users/x"},
	{"POST", "/api/v1/users"},
	{"PUT", "/api/v1/users/x"},
	{"DELETE", "/api/v1/users/x"},
}

func newApp(t *testing.T) *gin.Engine {
	t.Helper()
	oldEnv, oldConf := config.Env, config.Conf
	t.Cleanup(func() { config.Env, config.Conf = oldEnv, oldConf })
	config.Env, config.Conf = "test", config.Config{}
	setup := boot.MakeHandler()
	t.Cleanup(func() { _ = setup.DB.Close() })
	return router.NewHandlerRouter(setup).RouterWithMiddleware()
}

func send(app *gin.Engine, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	return w
}

func TestLoginLokalMatiSaatSSOAktif(t *testing.T) {
	t.Setenv("GIN_BOILERPLATE_SSOT_ENABLED", "true")
	t.Setenv("GIN_BOILERPLATE_SSOT_BASEURL", "https://sso.example")
	t.Setenv("GIN_BOILERPLATE_SSOT_APPID", "CONTOH-APP")
	app := newApp(t)

	for _, r := range localRoutes {
		assert.Equal(t, http.StatusNotFound, send(app, r.method, r.path, "{}", "").Code, "%s %s", r.method, r.path)
	}
	assert.Equal(t, http.StatusUnauthorized, send(app, "GET", "/api/v1/sso/me", "", "").Code)
}

func TestLoginLokalJalanSaatSSOMati(t *testing.T) {
	app := newApp(t)

	for _, r := range localRoutes {
		assert.NotEqual(t, http.StatusNotFound, send(app, r.method, r.path, "{}", "").Code, "%s %s", r.method, r.path)
	}

	email := fmt.Sprintf("uji-%d@example.com", time.Now().UnixNano())
	body := fmt.Sprintf(`{"name":"Uji","email":%q,"password":"sandi-uji-123"}`, email)
	w := send(app, "POST", "/api/v1/auth/register", body, "")
	require.Less(t, w.Code, 300, w.Body.String())

	w = send(app, "POST", "/api/v1/auth/login", fmt.Sprintf(`{"email":%q,"password":"sandi-uji-123"}`, email), "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var res struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	var token string
	for _, k := range []string{"token", "access_token", "accessToken"} {
		if s, ok := res.Data[k].(string); ok {
			token = s
		}
	}
	require.NotEmpty(t, token, w.Body.String())

	assert.Equal(t, http.StatusOK, send(app, "GET", "/api/v1/auth/profile", "", token).Code)
	assert.Equal(t, http.StatusOK, send(app, "GET", "/api/v1/users", "", token).Code)
	assert.Equal(t, http.StatusNotFound, send(app, "GET", "/api/v1/sso/me", "", "").Code)
}
