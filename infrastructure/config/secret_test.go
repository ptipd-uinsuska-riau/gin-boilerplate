package config

import (
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const strongKey = "kunci-uji-yang-cukup-panjang-0123456789"

func TestValidateSecretKey(t *testing.T) {
	rejected := []string{
		"", "supersecret", "pendek", strings.Repeat("a", 31),
		"your-secret-key-change-this-in-production",
		"super-secret-jwt-key-at-least-32-chars",
	}
	for _, key := range rejected {
		for _, env := range [][2]string{{"prod", ""}, {"dev", ""}, {"uat", "uat"}, {"test", ""}, {"local", "prod"}} {
			assert.Error(t, validateSecretKey(key, env[0], env[1]), "%q %v", key, env)
		}
		assert.NoError(t, validateSecretKey(key, "local", ""), key)
		assert.NoError(t, validateSecretKey(key, "local", "LOCAL"), key)
	}
	assert.NoError(t, validateSecretKey(strings.Repeat("a", 32), "prod", ""))
	assert.NoError(t, validateSecretKey(strongKey, "prod", "prod"))
}

func TestBootKunciBawaan(t *testing.T) {
	clear := func(t *testing.T) {
		t.Setenv("GIN_BOILERPLATE_SECRETKEY", "")
		t.Setenv("GIN_BOILERPLATE_SECRET_KEY", "")
	}
	t.Run("non-local gagal", func(t *testing.T) {
		clear(t)
		assert.True(t, boot(t, "prod"))
	})
	t.Run("local diizinkan", func(t *testing.T) {
		clear(t)
		assert.False(t, boot(t, "local"))
		assert.Equal(t, "supersecret", Conf.SecretKey)
	})
	t.Run("tanpa flag tetapi env prod", func(t *testing.T) {
		clear(t)
		t.Setenv("GIN_BOILERPLATE_ENV", "prod")
		assert.True(t, boot(t, "local"))
	})
	t.Run("kunci kuat", func(t *testing.T) {
		clear(t)
		t.Setenv("GIN_BOILERPLATE_SECRETKEY", strongKey)
		assert.False(t, boot(t, "prod"))
	})
}

func TestEjaanLamaKunci(t *testing.T) {
	warnings := func(hook *logtest.Hook) string {
		var out []string
		for _, e := range hook.AllEntries() {
			if e.Level == log.WarnLevel {
				out = append(out, e.Message)
			}
		}
		return strings.Join(out, "\n")
	}
	t.Run("diterima dengan peringatan", func(t *testing.T) {
		hook := logtest.NewGlobal()
		t.Setenv("GIN_BOILERPLATE_SECRETKEY", "")
		t.Setenv("GIN_BOILERPLATE_SECRET_KEY", strongKey)
		require.False(t, boot(t, "prod"))
		assert.Equal(t, strongKey, Conf.SecretKey)
		assert.Contains(t, warnings(hook), "GIN_BOILERPLATE_SECRET_KEY")
		assert.NotContains(t, warnings(hook), strongKey)
	})
	t.Run("ejaan baru menang", func(t *testing.T) {
		t.Setenv("GIN_BOILERPLATE_SECRETKEY", strongKey)
		t.Setenv("GIN_BOILERPLATE_SECRET_KEY", strongKey+"-lama")
		require.False(t, boot(t, "prod"))
		assert.Equal(t, strongKey, Conf.SecretKey)
	})
}
