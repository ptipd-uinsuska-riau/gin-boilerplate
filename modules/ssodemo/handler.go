// Package ssodemo berisi contoh rute terlindung SSO SDM. Salin polanya ke modul
// aplikasi, lalu hapus paket ini.
package ssodemo

import (
	"net/http"

	"gin-boilerplate/infrastructure/httplib"
	"gin-boilerplate/infrastructure/sso"

	"github.com/gin-gonic/gin"
	ssotauth "github.com/ptipd-uinsuska-riau/go-ssot-auth"
)

// PermissionView adalah contoh kode izin. Kode izin SDM berlaku global lintas
// aplikasi, jadi selalu beri awalan nama aplikasi.
const PermissionView = "contohapp.data-lihat"

// Register mendaftarkan contoh rute:
//   - GET /me     : cukup login.
//   - GET /contoh : login dan izin PermissionView.
func Register(group *gin.RouterGroup, guard sso.Guard) {
	group.Use(guard.AuthMiddleware())
	group.GET("/me", func(c *gin.Context) {
		idSDM, _ := ssotauth.GetUserID(c)
		nip, _ := ssotauth.GetUserNIP(c)
		email, _ := ssotauth.GetUserEmail(c)
		unitID, _ := ssotauth.GetUserUnitID(c)
		httplib.SetSuccessResponse(c, 1, http.StatusOK, "Profil SSO", gin.H{
			"id_sdm": idSDM, "nip": nip, "email": email, "unit_id": unitID,
		})
	})
	group.GET("/contoh", guard.RequirePermission(PermissionView), func(c *gin.Context) {
		httplib.SetSuccessResponse(c, 1, http.StatusOK, "Anda punya izin "+PermissionView, nil)
	})
}
