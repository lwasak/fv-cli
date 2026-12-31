package validate

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/lwasak/fv-cli/internal/config"
)

// ministryDomain is the domain every KSeF address must be under. The KSeF login is signed
// with the user's certificate and the invoices are legally binding, so an override may follow
// the Ministry to a new host but may not leave its domain.
const ministryDomain = "mf.gov.pl"

// Endpoints checks the [endpoints] table and returns all findings.
func Endpoints(e config.Endpoints) []Finding {
	var out []Finding
	add := func(key string, err error) {
		if err != nil {
			out = append(out, Finding{Key: "endpoints." + key, Message: err.Error()})
		}
	}
	envs := []config.Env{config.EnvTest, config.EnvDemo, config.EnvProd}
	for _, env := range envs {
		v := e.KSeFOverride(env)
		if v == "" {
			continue
		}
		key := "ksef_" + string(env)
		host, err := serviceHost(v)
		if err != nil {
			add(key, err)
			continue
		}
		if !strings.HasSuffix(host, "."+ministryDomain) {
			add(key, fmt.Errorf("host %s is not under %s; KSeF logins and invoices go to the Ministry's servers only", host, ministryDomain))
			continue
		}
		// An address of another environment would, for example, send a "demo" invoice to
		// production without the PRODUCTION confirmation.
		for _, other := range envs {
			if other == env {
				continue
			}
			def, _ := serviceHost(config.DefaultKSeFURL(other))
			used, _ := serviceHost(e.KSeFURL(other))
			if host == def || host == used {
				add(key, fmt.Errorf("host %s belongs to the %s environment", host, other))
				break
			}
		}
	}
	for _, x := range []struct{ key, v string }{
		{"white_list", e.WhiteList}, {"vies", e.VIES}, {"nbp", e.NBP},
	} {
		if x.v != "" {
			_, err := serviceHost(x.v)
			add(x.key, err)
		}
	}
	return out
}

// serviceHost checks a service base URL and returns its host in lower case.
func serviceHost(v string) (string, error) {
	u, err := url.Parse(v)
	if err != nil {
		return "", errors.New("is not a valid URL")
	}
	host := strings.ToLower(u.Hostname())
	switch {
	case u.Scheme != "https":
		return "", errors.New("must start with https://")
	case host == "" || strings.HasSuffix(host, ".") || strings.ContainsAny(v, " \t\r\n"):
		return "", errors.New("needs a host name, e.g. https://api.example.com")
	case u.User != nil:
		return "", errors.New("must not contain a user name or password")
	case u.RawQuery != "" || u.ForceQuery || strings.Contains(v, "#"):
		return "", errors.New("must be a base URL without ? or #")
	}
	return host, nil
}
