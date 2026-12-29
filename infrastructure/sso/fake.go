package sso

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// FakeTokenPrefix: "Authorization: Bearer palsu:<uuid id_sdm>".
const FakeTokenPrefix = "palsu:"

// fakeGuard adalah penjaga pengembangan: tanpa SDM, semua izin diberikan.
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

func (fakeGuard) RequirePermission(string) gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}
