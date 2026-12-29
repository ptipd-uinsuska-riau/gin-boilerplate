package config

import (
	"fmt"
	"os"
	"slices"
	"strings"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// envPrefix adalah awalan semua env aplikasi; ganti saat proyek dinamai ulang.
const envPrefix = "GIN_BOILERPLATE"

const minSecretKeyLength = 32

// exampleSecretKeys adalah nilai bawaan dan contoh yang pernah tertulis di repo.
// Semuanya publik, jadi ditolak walau panjangnya cukup.
var exampleSecretKeys = []string{
	"supersecret",
	"your-secret-key",
	"your_secret_key",
	"your-jwt-secret-key",
	"your-super-secret-jwt-key",
	"your-production-secret-key",
	"your-secret-key-change-this-in-production",
	"super-secret-jwt-key-at-least-32-chars",
}

// bindSecretKey membaca secretKey dari <PREFIX>_SECRETKEY. Ejaan <PREFIX>_SECRET_KEY,
// yang dulu tertulis di dokumen deploy, masih diterima dengan peringatan.
func bindSecretKey(v *viper.Viper) {
	const name, legacy = envPrefix + "_SECRETKEY", envPrefix + "_SECRET_KEY"
	// Galat BindEnv hanya terjadi bila kunci kosong.
	_ = v.BindEnv("secretKey", name, legacy)

	switch {
	case os.Getenv(legacy) == "":
	case os.Getenv(name) == "":
		log.Warnf("Env %s adalah ejaan lama; ganti menjadi %s", legacy, name)
	default:
		log.Warnf("Env %s diabaikan karena %s terisi; hapus yang lama", legacy, name)
	}
}

// validateSecretKey menolak kunci JWT lemah di luar env local. env adalah flag
// -env; appEnv adalah kunci `env` di config atau <PREFIX>_ENV (boleh kosong).
// Nilai kunci tidak pernah dimasukkan ke pesan galat.
func validateSecretKey(key, env, appEnv string) error {
	if env == "local" && (appEnv == "" || strings.EqualFold(appEnv, "local")) {
		return nil
	}
	return weakSecretKey(key)
}

// weakSecretKey menilai kuncinya saja, tanpa melihat env.
func weakSecretKey(key string) error {
	key = strings.TrimSpace(key)
	if slices.Contains(exampleSecretKeys, key) {
		return fmt.Errorf("secretKey masih nilai bawaan/contoh; isi %s_SECRETKEY dengan nilai acak", envPrefix)
	}
	if len(key) < minSecretKeyLength {
		return fmt.Errorf("secretKey minimal %d karakter di luar env local; isi %s_SECRETKEY", minSecretKeyLength, envPrefix)
	}
	return nil
}
