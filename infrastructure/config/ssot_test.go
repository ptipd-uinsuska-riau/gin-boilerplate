package config

import (
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validSSOT() SSOTConfig {
	return SSOTConfig{Enabled: true, BaseURL: "https://sso.example", AppID: "CONTOH-APP", VerifyMode: VerifySDM}
}

func TestSSOTConfigValidate(t *testing.T) {
	cases := []struct {
		name    string
		env     string
		appEnv  string
		mutate  func(*SSOTConfig)
		wantErr string
	}{
		{name: "mati tanpa isian", env: "prod", mutate: func(c *SSOTConfig) { *c = SSOTConfig{} }},
		{name: "sdm tanpa secretKey", env: "prod", mutate: func(*SSOTConfig) {}},
		{name: "remote tanpa secretKey", env: "prod", mutate: func(c *SSOTConfig) { c.VerifyMode = VerifyRemote }},
		{name: "baseUrl kosong", env: "prod", mutate: func(c *SSOTConfig) { c.BaseURL = "" }, wantErr: "ssot.baseUrl"},
		{name: "baseUrl tanpa skema", env: "prod", mutate: func(c *SSOTConfig) { c.BaseURL = "sso.example" }, wantErr: "ssot.baseUrl"},
		{name: "http di luar local", env: "prod", mutate: func(c *SSOTConfig) { c.BaseURL = "http://sso.example" }, wantErr: "https"},
		{name: "http di local", env: "local", mutate: func(c *SSOTConfig) { c.BaseURL = "http://sso.example" }, wantErr: "https"},
		{name: "http localhost", env: "local", mutate: func(c *SSOTConfig) { c.BaseURL = "http://localhost:9" }},
		{name: "http loopback", env: "test", mutate: func(c *SSOTConfig) { c.BaseURL = "http://127.0.0.1:9" }},
		{name: "appId kosong", env: "prod", mutate: func(c *SSOTConfig) { c.AppID = " " }, wantErr: "ssot.appId"},
		{name: "verifyMode asing", env: "prod", mutate: func(c *SSOTConfig) { c.VerifyMode = "lokal" }, wantErr: "ssot.verifyMode"},
		{name: "local tanpa secretKey", env: "prod", mutate: func(c *SSOTConfig) { c.VerifyMode = VerifyLocal }, wantErr: "ssot.secretKey"},
		{name: "palsu di local", env: "local", appEnv: "local", mutate: func(c *SSOTConfig) { *c = SSOTConfig{Enabled: true, Palsu: true} }},
		{name: "palsu tanpa kunci env di config", env: "local", mutate: func(c *SSOTConfig) { c.Palsu = true }, wantErr: "ssot.palsu"},
		{name: "palsu di prod", env: "prod", mutate: func(c *SSOTConfig) { c.Palsu = true }, wantErr: "ssot.palsu"},
		{name: "palsu di prod walau SSO mati", env: "prod", mutate: func(c *SSOTConfig) { *c = SSOTConfig{Palsu: true} }, wantErr: "ssot.palsu"},
		{name: "palsu, berkas config mengaku prod", env: "local", appEnv: "prod", mutate: func(c *SSOTConfig) { c.Palsu = true }, wantErr: "ssot.palsu"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := validSSOT()
			tc.mutate(&c)
			err := c.Validate(tc.env, tc.appEnv)
			if tc.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestSSOTAudiences(t *testing.T) {
	c := validSSOT()
	assert.Equal(t, []string{"CONTOH-APP"}, c.Audiences())
	c.AllowedAudiences = " A-APP, ,B-APP "
	assert.Equal(t, []string{"A-APP", "B-APP"}, c.Audiences())
}

// initialise menjalankan boot dengan kunci JWT yang sah, supaya hanya SSO yang dinilai.
func initialise(t *testing.T, env string) bool {
	t.Helper()
	t.Setenv("GIN_BOILERPLATE_SECRETKEY", strongKey)
	return boot(t, env)
}

// boot menjalankan Initialize dan melaporkan apakah ia dihentikan (Fatal).
func boot(t *testing.T, env string) (fatal bool) {
	t.Helper()
	logger := log.StandardLogger()
	oldExit, oldEnv, oldConf := logger.ExitFunc, Env, Conf
	t.Cleanup(func() { logger.ExitFunc, Env, Conf = oldExit, oldEnv, oldConf })
	logger.ExitFunc = func(int) { fatal = true }
	Env, Conf = env, Config{}
	Initialize()
	return fatal
}

func TestSSOTBawaanMati(t *testing.T) {
	require.False(t, initialise(t, "prod"))
	assert.False(t, Conf.SSOT.Enabled)
	assert.False(t, Conf.SSOT.Palsu)
	assert.Equal(t, VerifySDM, Conf.SSOT.VerifyMode)
}

func TestSSOTDariEnv(t *testing.T) {
	for k, v := range map[string]string{
		"ENABLED": "true", "BASEURL": "https://sso.example", "APPID": "CONTOH-APP",
		"SECRETKEY": "rahasia-uji", "VERIFYMODE": "local", "ALLOWEDAUDIENCES": "A-APP,B-APP",
	} {
		t.Setenv("GIN_BOILERPLATE_SSOT_"+k, v)
	}
	require.False(t, initialise(t, "prod"))
	assert.Equal(t, SSOTConfig{
		Enabled: true, BaseURL: "https://sso.example", AppID: "CONTOH-APP",
		SecretKey: "rahasia-uji", VerifyMode: VerifyLocal, AllowedAudiences: "A-APP,B-APP",
	}, Conf.SSOT)
}

func TestSSOTBootGagal(t *testing.T) {
	t.Run("aktif tanpa konfigurasi", func(t *testing.T) {
		t.Setenv("GIN_BOILERPLATE_SSOT_ENABLED", "true")
		assert.True(t, initialise(t, "prod"))
	})
	t.Run("palsu tanpa flag di server yang mengaku prod", func(t *testing.T) {
		t.Setenv("GIN_BOILERPLATE_ENV", "prod")
		t.Setenv("GIN_BOILERPLATE_SSOT_PALSU", "true")
		assert.True(t, initialise(t, "local"))
	})
	t.Run("palsu hanya dengan flag bawaan", func(t *testing.T) {
		t.Setenv("GIN_BOILERPLATE_SSOT_PALSU", "true")
		assert.True(t, initialise(t, "local"))
	})
	t.Run("palsu di luar local", func(t *testing.T) {
		t.Setenv("GIN_BOILERPLATE_SSOT_PALSU", "true")
		assert.True(t, initialise(t, "prod"))
	})
}
