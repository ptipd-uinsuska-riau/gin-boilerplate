package sso

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gin-boilerplate/infrastructure/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	ssotauth "github.com/ptipd-uinsuska-riau/go-ssot-auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const idSDM = "01987e74-ada6-7891-a0dd-296ae3bd22d1"

// sdmTiruan meniru dua endpoint SDM yang dipanggil pustaka.
func sdmTiruan(t *testing.T, revoked bool) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/auth/validate-token":
			if revoked {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"status": 1, "id_sdm": idSDM})
		case "/permission/check-permission":
			var req struct {
				AppID      string `json:"app_id"`
				Permission string `json:"permission"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			ok := req.AppID == "CONTOH-APP" && req.Permission == "contohapp.data-lihat"
			_ = json.NewEncoder(w).Encode(map[string]any{"status": 1, "data": map[string]any{"has_permission": ok}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func token(t *testing.T, aud string) string {
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id_sdm": idSDM, "session_id": "sess-uji", "token_type": "access",
		"aud": aud, "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("rahasia-uji"))
	require.NoError(t, err)
	return "Bearer " + s
}

func call(g Guard, permission, header string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", g.AuthMiddleware(), g.RequirePermission(permission), func(c *gin.Context) {
		id, _ := ssotauth.GetUserID(c)
		c.String(http.StatusOK, id)
	})
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	req.RemoteAddr = "127.0.0.1:50000"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func realGuard(t *testing.T, mode, secret string, revoked bool) Guard {
	g, err := New(config.SSOTConfig{
		Enabled: true, BaseURL: sdmTiruan(t, revoked).URL + "/", AppID: "CONTOH-APP",
		SecretKey: secret, VerifyMode: mode,
	}, "test", "")
	require.NoError(t, err)
	require.NotNil(t, g)
	return g
}

func TestNewMati(t *testing.T) {
	g, err := New(config.SSOTConfig{}, "prod", "")
	require.NoError(t, err)
	assert.Nil(t, g)
}

func TestNewMenolakConfigTidakSah(t *testing.T) {
	_, err := New(config.SSOTConfig{Enabled: true}, "prod", "")
	assert.Error(t, err)
	_, err = New(config.SSOTConfig{Enabled: true, Palsu: true}, "prod", "")
	assert.Error(t, err)
}

func TestGuardSSOT(t *testing.T) {
	g := realGuard(t, config.VerifyRemote, "rahasia-uji", false)
	w := call(g, "contohapp.data-lihat", token(t, "CONTOH-APP"))
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, idSDM, w.Body.String())

	assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", "").Code)
	assert.Equal(t, http.StatusForbidden, call(g, "contohapp.data-hapus", token(t, "CONTOH-APP")).Code)
	assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", token(t, "SDM-APP")).Code, "audiens aplikasi lain")
	assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", "Bearer palsu:"+idSDM).Code, "token palsu di guard asli")
}

func TestGuardSSOTTokenDicabut(t *testing.T) {
	g := realGuard(t, config.VerifyRemote, "rahasia-uji", true)
	assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", token(t, "CONTOH-APP")).Code)
}

func TestGuardSSOTLocalTanpaValidateToken(t *testing.T) {
	// Mode local tidak memanggil validate-token, jadi pencabutan tidak terlihat di sana.
	g := realGuard(t, config.VerifyLocal, "rahasia-uji", true)
	assert.Equal(t, http.StatusOK, call(g, "contohapp.data-lihat", token(t, "CONTOH-APP")).Code)
	salah := realGuard(t, config.VerifyLocal, "kunci-lain", false)
	assert.Equal(t, http.StatusUnauthorized, call(salah, "contohapp.data-lihat", token(t, "CONTOH-APP")).Code)
}

func TestGuardPalsu(t *testing.T) {
	g, err := New(config.SSOTConfig{Enabled: true, Palsu: true}, "local", "local")
	require.NoError(t, err)
	w := call(g, "apa.saja", "Bearer "+FakeTokenPrefix+idSDM)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, idSDM, w.Body.String())
	for _, h := range []string{
		"", idSDM, "Bearer " + idSDM, "Bearer palsu:bukan-uuid",
		"Bearer palsu:00000000-0000-0000-0000-000000000000",
	} {
		assert.Equal(t, http.StatusUnauthorized, call(g, "apa.saja", h).Code, h)
	}
}

func TestGuardPalsuHanyaLoopback(t *testing.T) {
	g, err := newFake("local")
	require.NoError(t, err)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", g.AuthMiddleware(), func(c *gin.Context) { c.Status(http.StatusOK) })
	get := func(remote, header string) int {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.RemoteAddr = remote
		req.Header.Set("Authorization", "Bearer "+FakeTokenPrefix+idSDM)
		if header != "" {
			req.Header.Set(header, "127.0.0.1")
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	assert.Equal(t, http.StatusOK, get("[::1]:50000", ""))
	assert.Equal(t, http.StatusForbidden, get("10.0.0.7:50000", ""))
	assert.Equal(t, http.StatusForbidden, get("127.0.0.1:50000", "X-Forwarded-For"), "di balik reverse proxy")
	assert.Equal(t, http.StatusForbidden, get("127.0.0.1:50000", "X-Real-IP"), "di balik reverse proxy")
}

func TestNewFakeHanyaLocal(t *testing.T) {
	for _, env := range []string{"", "dev", "uat", "prod", "test", "LOCAL"} {
		_, err := newFake(env)
		assert.Error(t, err, env)
	}
}
