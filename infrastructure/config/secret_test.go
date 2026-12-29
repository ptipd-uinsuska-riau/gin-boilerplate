package config

import (
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"github.com/spf13/viper"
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

// Kunci yang tertulis di berkas config repo bersifat publik.
func TestKunciDiRepoDitolak(t *testing.T) {
	for _, file := range []string{"config.test.yaml", "config.local.yaml.example"} {
		v := viper.New()
		v.SetConfigFile("../../" + file)
		v.SetConfigType("yaml")
		require.NoError(t, v.ReadInConfig(), file)
		require.NotEmpty(t, v.GetString("secretKey"), file)
		assert.Error(t, validateSecretKey(v.GetString("secretKey"), "prod", ""), file)
	}
}

func TestSpasiTidakMeloloskanKunci(t *testing.T) {
	assert.Error(t, validateSecretKey("super-secret-jwt-key-at-least-32-chars \n", "prod", ""))
	assert.Error(t, validateSecretKey(strings.Repeat(" ", 40), "prod", ""))
}

func TestKunciLemahDiLocalDiperingatkan(t *testing.T) {
	hook := logtest.NewGlobal()
	t.Setenv("GIN_BOILERPLATE_SECRETKEY", "")
	t.Setenv("GIN_BOILERPLATE_SECRET_KEY", "")
	require.False(t, boot(t, "local"))
	var found bool
	for _, e := range hook.AllEntries() {
		found = found || (e.Level == log.WarnLevel && strings.Contains(e.Message, "secretKey"))
	}
	assert.True(t, found)
}

func TestRedisDariEnv(t *testing.T) {
	for k, val := range map[string]string{"ENABLEREDIS": "true", "HOST": "redis", "PORT": "6380", "PASSWORD": "sandi", "DB": "2"} {
		t.Setenv("GIN_BOILERPLATE_REDIS_"+k, val)
	}
	require.False(t, initialise(t, "local"))
	assert.Equal(t, RedisConfig{EnableRedis: true, Host: "redis", Port: 6380, Password: "sandi", DB: 2}, Conf.Redis)
}
