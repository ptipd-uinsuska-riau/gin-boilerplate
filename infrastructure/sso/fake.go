package sso

import (
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// FakeTokenPrefix: "Authorization: Bearer palsu:<uuid id_sdm>".
const FakeTokenPrefix = "palsu:"

// fakeGuard adalah penjaga pengembangan: tanpa SDM, semua izin diberikan, dan hanya
// untuk permintaan langsung dari mesin ini.
type fakeGuard struct{}

// newFake menolak env selain local (lapis kedua setelah SSOTConfig.Validate).
func newFake(env string) (Guard, error) {
	if env != "local" {
		return nil, errors.New("sso: penjaga palsu hanya untuk env local")
	}
	return fakeGuard{}, nil
}

func (fakeGuard) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !direct(c.Request) {
			Abort(c, http.StatusForbidden, "AUTH_FAKE_REMOTE", "Penjaga palsu hanya melayani permintaan langsung dari localhost.")
			return
		}
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		raw, fake := strings.CutPrefix(token, FakeTokenPrefix)
		id, err := uuid.Parse(raw)
		if !ok || !fake || err != nil || id == uuid.Nil {
			Abort(c, http.StatusUnauthorized, "AUTH_TOKEN_INVALID", "Pakai \"Bearer palsu:<uuid id_sdm>\".")
			return
		}
		SetIdentity(c, id.String(), token)
		c.Next()
	}
}

// direct: pemanggil ada di mesin ini dan tidak lewat reverse proxy.
func direct(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback() && r.Header.Get("X-Forwarded-For") == "" && r.Header.Get("X-Real-IP") == ""
}

func (fakeGuard) RequirePermission(string) gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}
