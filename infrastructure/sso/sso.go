// Package sso memasang login SSO SDM (go-ssot-auth) di balik antarmuka Guard,
// sehingga handler dapat diuji tanpa SDM (lihat paket ssotest).
//
// Identitas dibaca handler lewat fungsi pustaka: ssotauth.GetUserID (id_sdm),
// ssotauth.GetUserNIP, ssotauth.GetUserUnitID, dan seterusnya.
package sso

import (
	"fmt"
	"strings"
	"time"

	"gin-boilerplate/infrastructure/config"

	"github.com/gin-gonic/gin"
	ssotauth "github.com/ptipd-uinsuska-riau/go-ssot-auth"
	ssotkeys "github.com/ptipd-uinsuska-riau/go-ssot-auth/auth"
	log "github.com/sirupsen/logrus"
)

// Guard adalah penjaga autentikasi dan izin.
type Guard interface {
	// AuthMiddleware memvalidasi token dan memasang identitas pengguna.
	AuthMiddleware() gin.HandlerFunc
	// RequirePermission menolak (403) pengguna tanpa izin. Pasang SESUDAH AuthMiddleware.
	RequirePermission(permission string) gin.HandlerFunc
}

// New menyusun Guard dari konfigurasi. Guard nil (tanpa galat) berarti SSO mati:
// pemanggil TIDAK boleh mendaftarkan rute yang seharusnya terlindung.
func New(c config.SSOTConfig, env, appEnv string) (Guard, error) {
	if err := c.Validate(env, appEnv); err != nil {
		return nil, err
	}
	if !c.Enabled {
		return nil, nil
	}
	if c.Palsu {
		log.Warn("SSO PALSU aktif: token \"palsu:<id_sdm>\" diterima dengan SEMUA izin. Hanya untuk pengembangan lokal.")
		return newFake(env)
	}

	base := strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	// config.Validate sudah menolak nilai lain.
	mode := ssotauth.VerifySDM
	switch c.VerifyMode {
	case config.VerifyRemote:
		mode = ssotauth.VerifyRemote
	case config.VerifyLocal:
		mode = ssotauth.VerifyLocal
	}
	cfg := ssotauth.Config{
		BaseURL:    base,
		SecretKey:  strings.TrimSpace(c.SecretKey),
		AppID:      strings.TrimSpace(c.AppID),
		Timeout:    5 * time.Second,
		VerifyMode: mode,
		// Diisi juga pada mode local, supaya token EdDSA tetap diterima.
		JWKSURL:            base + "/.well-known/jwks.json",
		AllowedAudiences:   c.Audiences(),
		ValidateCacheTTL:   time.Minute,
		PermissionCacheTTL: time.Minute,
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("sso: %w", err)
	}
	return ssotauth.New(cfg), nil
}

// SetIdentity memasang identitas di context dengan kunci yang sama seperti
// pustaka. Dipakai penjaga palsu dan ssotest; kode aplikasi tidak memerlukannya.
func SetIdentity(c *gin.Context, idSDM, token string) {
	c.Set(ssotkeys.KeyUserID, idSDM)
	c.Set(ssotkeys.KeyUserNIP, "")
	c.Set(ssotkeys.KeyUserEmail, "")
	c.Set(ssotkeys.KeyUserUnitID, "")
	c.Set(ssotkeys.KeySessionID, "sesi-tiruan")
	c.Set(ssotkeys.KeyToken, token)
}

// Abort menjawab galat dengan bentuk yang sama seperti go-ssot-auth.
func Abort(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"status": 0, "error_code": code, "error_msg": message})
}
