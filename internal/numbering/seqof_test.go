package numbering

import "testing"

func TestSeqOf(t *testing.T) {
	issue := d(2026, 12, 31)
	tests := []struct {
		pattern, number string
		r               Reset
		want            int
		ok              bool
	}{
		{DefaultPattern, "FV/2026/12/001", ResetMonthly, 1, true},
		{DefaultPattern, "FV/2026/12/1000", ResetMonthly, 1000, true},
		{DefaultPattern, "FV/2026/11/007", ResetMonthly, 0, false},
		{DefaultPattern, "FV/2025/12/007", ResetMonthly, 0, false},
		{DefaultPattern, "FV/2026/12/01", ResetMonthly, 0, false},
		{DefaultPattern, "FV/2026/12/000", ResetMonthly, 0, false},
		{DefaultPattern, "FS 1/12/2026", ResetMonthly, 0, false},
		{DefaultPattern, "XFV/2026/12/001", ResetMonthly, 0, false},
		{DefaultPattern, "FV/2026/03/009", ResetYearly, 9, true},
		{"FV/{SEQ}", "FV/12", ResetNever, 12, true},
		{"{MM}/{SEQ}", "03/12", ResetNever, 12, true},
		{"{YYYY}{MM}{DD}{SEQ}", "2026120112", ResetMonthly, 12, true},
		{"A.{YY}-{SEQ}", "A.26-5", ResetYearly, 5, true},
		{"A.{YY}-{SEQ}", "Ax26-5", ResetYearly, 0, false},
		{"no sequence", "no sequence", ResetNever, 0, false},
	}
	for _, tt := range tests {
		if got, ok := SeqOf(tt.pattern, tt.r, issue, tt.number); got != tt.want || ok != tt.ok {
			t.Errorf("SeqOf(%q, %s, %q) = %d, %v; want %d, %v", tt.pattern, tt.r, tt.number, got, ok, tt.want, tt.ok)
		}
	}
}

func TestSeqOf_ReversesRender(t *testing.T) {
	for _, p := range []string{DefaultPattern, "FV/{YYYY}/{SEQ}", "{MM}/{SEQ}", "FV/{SEQ}", "{YYYY}{MM}{DD}{SEQ}", "{SEQ:2}/{DD}.{MM}.{YYYY}"} {
		for _, seq := range []int{1, 42, 1234} {
			n, err := Render(p, d(2026, 2, 9), seq)
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := SeqOf(p, DefaultReset(p), d(2026, 2, 27), n); !ok || got != seq {
				t.Errorf("%s: SeqOf(%q) = %d, %v; want %d", p, n, got, ok, seq)
			}
		}
	}
}

func TestPeriodRange(t *testing.T) {
	for _, tt := range []struct {
		r        Reset
		from, to string
	}{
		{ResetMonthly, "2028-02-01", "2028-02-29"},
		{ResetYearly, "2028-01-01", "2028-12-31"},
		{ResetNever, "2027-02-10", "2028-02-10"},
	} {
		if from, to := PeriodRange(tt.r, d(2028, 2, 10)); from != tt.from || to != tt.to {
			t.Errorf("PeriodRange(%s) = %s..%s, want %s..%s", tt.r, from, to, tt.from, tt.to)
		}
	}
	if _, to := PeriodRange(ResetMonthly, d(2026, 12, 31)); to != "2026-12-31" {
		t.Errorf("December ends %s", to)
	}
}
