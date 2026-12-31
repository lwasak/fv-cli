package cli

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/lwasak/fv-cli/internal/config"
	"github.com/lwasak/fv-cli/internal/ksef"
	"github.com/lwasak/fv-cli/internal/ksef/ksefake"
	"github.com/lwasak/fv-cli/internal/nbp"
	"github.com/lwasak/fv-cli/internal/registry"
	"github.com/lwasak/fv-cli/internal/store"
)

// addSale puts a sale of the seller on the fake KSeF that this archive knows nothing about,
// as if it was issued on another computer.
func (fx *sendFx) addSale(number, issue string) {
	fx.t.Helper()
	fx.q.Add(ksefake.QMeta{InvoiceNumber: number, IssueDate: issue, SellerNIP: ksefNIP, SellerName: "MOJA FIRMA",
		BuyerType: "Nip", BuyerID: supplierNIP, BuyerName: "ACME", Net: "200.00", VAT: "46.00", Gross: "246.00"},
		otherInvoiceXML(fx.t, number, issue, 20000, ksefNIP, "MOJA FIRMA", supplierNIP, "ACME"))
}

func (fx *sendFx) metadataQueries() int { return fx.fake.Count("POST", "/invoices/query/metadata") }

func TestIssue_ContinuesAfterNumbersUsedInKSeF(t *testing.T) {
	fx := newSendFx(t, nil)
	fx.addSale("FV/2026/10/001", "2026-10-01")
	fx.addSale("FV/2026/09/008", "2026-09-30") // another period
	fx.addSale("EXT/2026/77", "2026-10-02")    // another scheme
	code, out, errs := fx.run("issue", "--to", "acme", "--net", "100")
	if code != 0 || !strings.Contains(out, "FV/2026/10/002") {
		t.Fatalf("exit %d, the number must be 002:\n%s\n%s", code, out, errs)
	}
	if !strings.Contains(errs, "note: FV/2026/10/001 is already used in KSeF, so this invoice is FV/2026/10/002") {
		t.Errorf("stderr = %q", errs)
	}
	if fx.metadataQueries() != 1 || fx.postInvoiceCount() != 0 {
		t.Errorf("%d queries and %d sends, want 1 and 0", fx.metadataQueries(), fx.postInvoiceCount())
	}
	// the local counter goes on from there, and a discard does not bring the used number back
	if code, _, errs := fx.run("discard", "FV/2026/10/002"); code != 0 {
		t.Fatal(errs)
	}
	if _, out, _ := fx.run("issue", "--to", "acme", "--net", "100", "--no-ksef-check"); !strings.Contains(out, "FV/2026/10/002") {
		t.Errorf("after the discard: %s", out)
	}
	if fx.metadataQueries() != 1 {
		t.Error("--no-ksef-check asked KSeF")
	}
}

func TestIssue_KSeFDownFallsBackToCachedNumbers(t *testing.T) {
	fx := newSendFx(t, nil)
	fx.addSale("FV/2026/10/003", "2026-10-01")
	if code, _, errs := fx.run("list"); code != 0 {
		t.Fatal(errs)
	}
	fx.fake.Respond("POST", "/auth/challenge", 503, `{}`)
	code, out, errs := fx.run("issue", "--to", "acme", "--net", "100")
	if code != 0 || !strings.Contains(out, "FV/2026/10/004") {
		t.Fatalf("exit %d:\n%s\n%s", code, out, errs)
	}
	if !strings.Contains(errs, "warning: could not check the numbers used in KSeF") {
		t.Errorf("stderr = %q", errs)
	}
}

func TestSend_RefusesNumberAlreadyInKSeF(t *testing.T) {
	fx := newSendFx(t, nil)
	number := fx.issue() // 001, before KSeF is asked
	fx.addSale(number, "2026-10-01")
	if code, _, errs := fx.run("list"); code != 0 {
		t.Fatal(errs)
	}
	code, _, errs := fx.run("send", number, "--yes")
	if code != 1 || !strings.Contains(errs, "already used in KSeF by ") || !strings.Contains(errs, "fv discard "+number) {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if fx.postInvoiceCount() != 0 || fx.stateOf(number) != store.StateDraft {
		t.Errorf("%d sends, state %s", fx.postInvoiceCount(), fx.stateOf(number))
	}
	// the way out the message names: discard, issue again, get the next free number
	if code, _, errs := fx.run("discard", number); code != 0 {
		t.Fatal(errs)
	}
	if _, out, _ := fx.run("issue", "--to", "acme", "--net", "100"); !strings.Contains(out, sendNum2) {
		t.Errorf("the next number must be %s: %s", sendNum2, out)
	}
}

func TestIssue_NetKeepsTheOnlyPartyItem(t *testing.T) {
	const cfg = multiConfig + `
[items.fixed]
name = "Development {month_name_en}"
unit = "pcs"
unit_price = "25000"
quantity = "3"
vat_rate = "8"
index = "FIX-1"

[parties.single]
nip = "5252248481"
unit = "other"
items = ["fixed"]
`
	fx := newIssueFx(t, cfg)
	fx.mustIssue("--to", "single", "--net", "12345,67")
	m, err := fx.store().Load(config.EnvTest, "FV/2026/10/001")
	if err != nil {
		t.Fatal(err)
	}
	l := m.Lines[0]
	if len(m.Lines) != 1 || l.Description != "Development October" || l.Unit != "pcs" || l.Rate != "8" || l.Index != "FIX-1" ||
		l.Quantity != "1" || l.Net != 1234567 {
		t.Errorf("line = %+v", l)
	}
	if out := fx.mustIssue("--to", "single", "--net", "100", "--desc", "Extra"); !strings.Contains(out, "Extra") || !strings.Contains(out, "pcs") {
		t.Errorf("--desc replaces the text only:\n%s", out)
	}
	if out := fx.mustIssue("--to", "single"); !strings.Contains(out, "75 000,00") {
		t.Errorf("without --net the item's own price and quantity count:\n%s", out)
	}
	// several items: --net cannot belong to one of them, and fv says so
	code, _, errs := fx.run("issue", "--to", "monthly", "--net", "100")
	if code != 0 || !strings.Contains(errs, "note: the saved items of [parties.monthly] (dev, support) are not used") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

// TestReference_EndpointDefaultsMatchCode keeps the documented defaults equal to the addresses
// the program uses.
func TestReference_EndpointDefaultsMatchCode(t *testing.T) {
	want := map[string]string{
		"endpoints.ksef_test": ksef.BaseURL(config.EnvTest), "endpoints.ksef_demo": ksef.BaseURL(config.EnvDemo),
		"endpoints.ksef_prod": ksef.BaseURL(config.EnvProd), "endpoints.white_list": registry.DefaultWhiteListURL,
		"endpoints.vies": registry.DefaultVIESURL, "endpoints.nbp": nbp.BaseURL,
	}
	for _, e := range config.Reference {
		if w, ok := want[e.Key]; ok {
			if e.Default != w {
				t.Errorf("%s: documented %q, used %q", e.Key, e.Default, w)
			}
			delete(want, e.Key)
		}
	}
	if len(want) != 0 {
		t.Errorf("not documented: %v", want)
	}
}

// TestEndpoints_EveryCommandRefusesABadOverride checks that a command that does not validate
// the whole config still never uses a bad address.
func TestEndpoints_EveryCommandRefusesABadOverride(t *testing.T) {
	fx := newSendFx(t, nil)
	number := fx.issue()
	b, err := os.ReadFile(fx.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, []byte("\n[endpoints]\nksef_test = \"https://ksef.example.com/v2\"\n")...)
	if err := os.WriteFile(fx.cfgPath, b, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"send", number, "--yes"}, {"list"}, {"ksef", "check"}, {"status", number}, {"config", "validate"}, {"issue", "--to", "acme", "--net", "1"}} {
		if code, _, errs := fx.run(args...); code != 1 || !strings.Contains(errs, "endpoints.ksef_test: host ksef.example.com is not under mf.gov.pl") {
			t.Errorf("fv %v: exit %d, stderr %q", args, code, errs)
		}
	}
	if n := len(fx.fake.Requests()); n != 0 {
		t.Errorf("%d requests were made", n)
	}
}

func TestEndpoints_ConfigOverridesReachTheClients(t *testing.T) {
	s := &session{deps: Deps{Endpoints: nil}}
	for _, tc := range []struct{ cfg, def, want string }{
		{"", "https://default.example", "https://default.example"},
		{"https://mine.example", "https://default.example", "https://mine.example"},
	} {
		if got, hc := s.endpoint("nbp", firstNonEmpty(tc.cfg, tc.def)); got != tc.want || hc == (*http.Client)(nil) {
			t.Errorf("endpoint = %q", got)
		}
	}
	e := config.Endpoints{KSeFProd: "https://new.ksef.mf.gov.pl/v3"}
	if e.KSeFURL(config.EnvProd) != "https://new.ksef.mf.gov.pl/v3" || e.KSeFURL(config.EnvDemo) != ksef.BaseURL(config.EnvDemo) {
		t.Error("KSeFURL must use the override of its own environment only")
	}
}
