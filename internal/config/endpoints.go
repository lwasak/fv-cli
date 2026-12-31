package config

// Endpoints holds the [endpoints] table: the base URLs of the services fv talks to. An empty
// value means the built-in address. validate.Endpoints checks them before any command uses
// the config, so an override can never lead a KSeF login away from the Ministry's hosts.
type Endpoints struct {
	KSeFTest  string `toml:"ksef_test"`
	KSeFDemo  string `toml:"ksef_demo"`
	KSeFProd  string `toml:"ksef_prod"`
	WhiteList string `toml:"white_list"`
	VIES      string `toml:"vies"`
	NBP       string `toml:"nbp"`
}

// DefaultKSeFURL returns the built-in KSeF API base URL of env, or "" for an unknown one.
func DefaultKSeFURL(env Env) string {
	switch env {
	case EnvTest:
		return "https://api-test.ksef.mf.gov.pl/v2"
	case EnvDemo:
		return "https://api-demo.ksef.mf.gov.pl/v2"
	case EnvProd:
		return "https://api.ksef.mf.gov.pl/v2"
	}
	return ""
}

// KSeFOverride returns the configured KSeF base URL of env, or "" when it is not set.
func (e Endpoints) KSeFOverride(env Env) string {
	switch env {
	case EnvTest:
		return e.KSeFTest
	case EnvDemo:
		return e.KSeFDemo
	case EnvProd:
		return e.KSeFProd
	}
	return ""
}

// KSeFURL returns the KSeF base URL in use for env: the override, else the built-in one.
func (e Endpoints) KSeFURL(env Env) string {
	if v := e.KSeFOverride(env); v != "" {
		return v
	}
	return DefaultKSeFURL(env)
}
