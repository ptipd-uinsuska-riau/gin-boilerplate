package sso

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-boilerplate/infrastructure/config"

	"github.com/gin-gonic/gin"
	ssotauth "github.com/ptipd-uinsuska-riau/go-ssot-auth"
	sdmtiruan "github.com/ptipd-uinsuska-riau/go-ssot-auth/ssottest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const idSDM = "01987e74-ada6-7891-a0dd-296ae3bd22d1"

// pengguna mengembalikan pemegang satu izin dengan token untuk audiens aud.
func pengguna(aud string) sdmtiruan.User {
	return sdmtiruan.User{IDSDM: idSDM, Audience: []string{aud}, Permissions: []string{"contohapp.data-lihat"}}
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

func realGuard(t *testing.T, sdm *sdmtiruan.Server, mode, secret string) Guard {
	g, err := New(config.SSOTConfig{
		Enabled: true, BaseURL: sdm.URL + "/", AppID: "CONTOH-APP",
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
	sdm := sdmtiruan.New(t)
	// Bawaan sdm tidak memakai kunci; remote tanpa kunci juga bertanya ke SDM.
	for _, mode := range []string{config.VerifySDM, config.VerifyRemote} {
		t.Run(mode, func(t *testing.T) {
			g := realGuard(t, sdm, mode, "")
			bearer := func(u sdmtiruan.User) string { return "Bearer " + sdm.Login(u) }

			w := call(g, "contohapp.data-lihat", bearer(pengguna("CONTOH-APP")))
			assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
			assert.Equal(t, idSDM, w.Body.String())

			assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", "").Code)
			assert.Equal(t, http.StatusForbidden, call(g, "contohapp.data-hapus", bearer(pengguna("CONTOH-APP"))).Code)
			assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", bearer(pengguna("SDM-APP"))).Code, "audiens aplikasi lain")
			assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", "Bearer palsu:"+idSDM).Code, "token palsu di guard asli")

			dicabut := sdm.Login(pengguna("CONTOH-APP"))
			sdm.Revoke(dicabut)
			assert.Equal(t, http.StatusUnauthorized, call(g, "contohapp.data-lihat", "Bearer "+dicabut).Code, "token dicabut")
		})
	}
}

func TestGuardSDMTandaTanganKaranganDanGangguan(t *testing.T) {
	sdm := sdmtiruan.New(t)
	g := realGuard(t, sdm, config.VerifySDM, "")
	assert.Equal(t, http.StatusUnauthorized,
		call(g, "contohapp.data-lihat", "Bearer "+sdm.Forge(pengguna("CONTOH-APP"))).Code)

	token := sdm.Login(pengguna("CONTOH-APP"))
	sdm.SetStatus(http.StatusBadGateway)
	assert.Equal(t, http.StatusServiceUnavailable, call(g, "contohapp.data-lihat", "Bearer "+token).Code)
}

func TestGuardSSOTLocalTanpaValidateToken(t *testing.T) {
	// Mode local tidak memanggil validate-token, jadi pencabutan tidak terlihat di rute tanpa cek izin.
	sdm := sdmtiruan.New(t)
	token := sdm.Login(pengguna("CONTOH-APP"))
	g := realGuard(t, sdm, config.VerifyLocal, sdm.SecretKey())
	assert.Equal(t, http.StatusOK, call(g, "contohapp.data-lihat", "Bearer "+token).Code)
	assert.Zero(t, sdm.Calls("/v1/auth/validate-token"))
	salah := realGuard(t, sdm, config.VerifyLocal, "kunci-lain")
	assert.Equal(t, http.StatusUnauthorized, call(salah, "contohapp.data-lihat", "Bearer "+token).Code)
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
