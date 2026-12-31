package validate

import (
	"strings"
	"testing"

	"github.com/lwasak/fv-cli/internal/config"
)

func TestEndpoints(t *testing.T) {
	tests := []struct {
		name string
		e    config.Endpoints
		want string // "" means valid, else part of the only finding
	}{
		{"empty", config.Endpoints{}, ""},
		{"new ministry host", config.Endpoints{KSeFProd: "https://api2.ksef.mf.gov.pl/v3"}, ""},
		{"own default", config.Endpoints{KSeFDemo: "https://api-demo.ksef.mf.gov.pl/v2"}, ""},
		{"public services anywhere", config.Endpoints{WhiteList: "https://proxy.example.com/wl", VIES: "https://vies.example.com", NBP: "https://nbp.example.com:8443"}, ""},
		{"ksef outside the ministry", config.Endpoints{KSeFProd: "https://ksef.example.com/v2"}, "endpoints.ksef_prod: host ksef.example.com is not under mf.gov.pl"},
		{"look-alike suffix", config.Endpoints{KSeFProd: "https://evilmf.gov.pl/v2"}, "not under mf.gov.pl"},
		{"look-alike prefix", config.Endpoints{KSeFProd: "https://api.ksef.mf.gov.pl.example.com/v2"}, "not under mf.gov.pl"},
		{"user info trick", config.Endpoints{KSeFProd: "https://api.ksef.mf.gov.pl@example.com/v2"}, "user name"},
		{"demo to prod", config.Endpoints{KSeFDemo: "https://API.ksef.mf.gov.pl/v2"}, "endpoints.ksef_demo: host api.ksef.mf.gov.pl belongs to the prod environment"},
		{"demo to prod with a port", config.Endpoints{KSeFDemo: "https://api.ksef.mf.gov.pl:443/v2"}, "belongs to the prod"},
		{"demo to prod with a trailing dot", config.Endpoints{KSeFDemo: "https://api.ksef.mf.gov.pl./v2"}, "needs a host name"},
		{"http", config.Endpoints{WhiteList: "http://wykazpodatnikowvat.mf.gov.pl"}, "endpoints.white_list: must start with https://"},
		{"no scheme", config.Endpoints{NBP: "api.nbp.pl"}, "endpoints.nbp: must start with https://"},
		{"query", config.Endpoints{VIES: "https://ec.europa.eu/x?y=1"}, "endpoints.vies: must be a base URL"},
		{"no host", config.Endpoints{NBP: "https:///x"}, "needs a host name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Endpoints(tt.e)
			switch {
			case tt.want == "" && len(got) != 0:
				t.Errorf("unexpected findings: %v", got)
			case tt.want != "" && (len(got) != 1 || !strings.Contains(got[0].String(), tt.want)):
				t.Errorf("findings = %v, want one with %q", got, tt.want)
			}
		})
	}
	// An overridden prod host is protected as well as the built-in one.
	got := Endpoints(config.Endpoints{KSeFProd: "https://new.ksef.mf.gov.pl/v2", KSeFDemo: "https://new.ksef.mf.gov.pl/v2"})
	if len(got) == 0 {
		t.Error("demo and prod on the same host must be refused")
	}
}
