// Package ssotest menyediakan sso.Guard tiruan untuk uji handler: tanpa SDM,
// dengan izin yang ditentukan per id_sdm. Jangan diimpor kode produksi.
package ssotest

import (
	"net/http"
	"slices"
	"strings"

	"gin-boilerplate/infrastructure/sso"

	"github.com/gin-gonic/gin"
	ssotauth "github.com/ptipd-uinsuska-riau/go-ssot-auth"
)

const prefix = "Bearer uji:"

type guard map[string][]string

// New membuat penjaga tiruan dari peta id_sdm → daftar kode izin.
func New(permissions map[string][]string) sso.Guard { return guard(permissions) }

// Token membuat isi header Authorization untuk id_sdm.
func Token(idSDM string) string { return prefix + idSDM }

func (guard) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := strings.CutPrefix(c.GetHeader("Authorization"), prefix)
		if !ok || id == "" {
			sso.Abort(c, http.StatusUnauthorized, "AUTH_TOKEN_MISSING", "Token uji tidak ada.")
			return
		}
		sso.SetIdentity(c, id, "uji")
		c.Next()
	}
}

func (g guard) RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := ssotauth.GetUserID(c)
		if !slices.Contains(g[id], permission) {
			sso.Abort(c, http.StatusForbidden, "PERMISSION_DENIED", "Tidak punya izin "+permission)
			return
		}
		c.Next()
	}
}
