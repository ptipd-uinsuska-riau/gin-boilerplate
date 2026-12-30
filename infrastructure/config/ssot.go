package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Mode verifikasi token SSO.
const (
	// VerifySDM (bawaan): SDM yang menilai token (tanda tangan, kedaluwarsa,
	// pencabutan; di-cache 60 detik). Aplikasi tidak memegang kunci SDM.
	VerifySDM = "sdm"
	// VerifyRemote: EdDSA (dan HS256 bila secretKey diisi) diperiksa di sini, lalu token juga ditanyakan ke SDM.
	VerifyRemote = "remote"
	// VerifyLocal: tanda tangan diperiksa di sini saja; pencabutan token tidak terlihat
	// pada rute yang tidak memeriksa izin.
	VerifyLocal = "local"
)

// SSOTConfig mengatur login SSO SDM (pustaka go-ssot-auth). Bawaannya MATI.
type SSOTConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	BaseURL string `mapstructure:"baseUrl"`
	AppID   string `mapstructure:"appId"`
	// SecretKey adalah kunci penandatangan JWT SDM, BUKAN secretKey aplikasi ini.
	// Hanya untuk verifyMode remote/local; diabaikan pada sdm.
	SecretKey  string `mapstructure:"secretKey"`
	VerifyMode string `mapstructure:"verifyMode"`
	// AllowedAudiences: klaim aud yang diterima, dipisah koma. Kosong = AppID.
	AllowedAudiences string `mapstructure:"allowedAudiences"`
	// Palsu: penjaga pengembangan tanpa SDM. HANYA env local.
	Palsu bool `mapstructure:"palsu"`
}

// Audiences mengembalikan daftar aud yang diterima.
func (c SSOTConfig) Audiences() []string {
	var out []string
	for _, a := range strings.Split(c.AllowedAudiences, ",") {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	if len(out) == 0 {
		out = []string{strings.TrimSpace(c.AppID)}
	}
	return out
}

// Validate memeriksa konfigurasi SSO; boot wajib gagal bila tidak nil.
// env adalah flag -env; appEnv adalah kunci `env` di config atau GIN_BOILERPLATE_ENV.
func (c SSOTConfig) Validate(env, appEnv string) error {
	// Diperiksa walau SSO mati: sakelar palsu tidak boleh tertinggal di server.
	// Keduanya wajib "local": -env bawaannya sudah "local", jadi flag saja bukan bukti.
	if c.Palsu && (env != "local" || !strings.EqualFold(appEnv, "local")) {
		return fmt.Errorf("ssot.palsu hanya boleh di env local (-env=%q, env=%q)", env, appEnv)
	}
	if !c.Enabled || c.Palsu {
		return nil
	}

	var errs []error
	u, err := url.Parse(strings.TrimSpace(c.BaseURL))
	switch {
	case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		errs = append(errs, errors.New("ssot.baseUrl wajib berbentuk https://host"))
	case u.Scheme == "http" && !isLoopback(u.Hostname()):
		errs = append(errs, errors.New("ssot.baseUrl wajib https kecuali loopback: token pengguna dikirim ke sana"))
	}
	if strings.TrimSpace(c.AppID) == "" {
		errs = append(errs, errors.New("ssot.appId wajib diisi"))
	}
	switch c.VerifyMode {
	case VerifySDM, VerifyRemote:
	case VerifyLocal:
		if strings.TrimSpace(c.SecretKey) == "" {
			errs = append(errs, errors.New("ssot.secretKey wajib diisi pada verifyMode local"))
		}
	default:
		errs = append(errs, fmt.Errorf("ssot.verifyMode harus %q, %q, atau %q", VerifySDM, VerifyRemote, VerifyLocal))
	}
	return errors.Join(errs...)
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}
