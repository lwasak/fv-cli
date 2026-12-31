package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/lwasak/fv-cli/internal/ksef"
	"github.com/lwasak/fv-cli/internal/ksefcache"
	"github.com/lwasak/fv-cli/internal/listing"
	"github.com/lwasak/fv-cli/internal/numbering"
	"github.com/lwasak/fv-cli/internal/store"
)

// highestKSeFSeq returns the highest sequence number the seller already uses in KSeF in the
// counter period of issue, or 0. The local counter knows only this computer; KSeF also knows
// the invoices issued elsewhere. ask queries KSeF first (read-only); without it, or when KSeF
// cannot be reached, the rows cached by earlier queries are used. It never fails: a missing
// answer is a warning, and KSeF itself refuses a duplicate number.
func (s *session) highestKSeFSeq(cmd *cobra.Command, rc *runContext, pattern string, reset numbering.Reset, issue time.Time, ask bool) int {
	errw := s.deps.Stderr
	nip := rc.Config.Seller.NIP
	cache, err := ksefcache.Open(rc.Paths.DataDir, rc.Env, nip, s.deps.now)
	if err != nil {
		_, _ = fmt.Fprintf(errw, "warning: the numbers used in KSeF are not checked: %v\n", err)
		return 0
	}
	var metas []ksef.InvoiceMeta
	if ask {
		from, to := numbering.PeriodRange(reset, issue)
		got, err := s.syncKSeF(cmd, rc, cache, listing.SideSeller, listing.Range{From: from, To: to})
		metas = got
		if err != nil {
			_, _ = fmt.Fprintf(errw, "warning: could not check the numbers used in KSeF (%v); using the archive and the cached KSeF rows, "+
				"so compare the number with `fv list` before you send\n", err)
		}
	}
	entries, err := cache.InRange("", "")
	if err != nil {
		_, _ = fmt.Fprintf(errw, "warning: the KSeF cache is not used for numbering: %v\n", err)
	}
	for _, e := range entries {
		metas = append(metas, e.InvoiceMeta)
	}
	highest := 0
	for _, m := range metas {
		if m.SellerNIP != nip {
			continue
		}
		if n, ok := numbering.SeqOf(pattern, reset, issue, m.InvoiceNumber); ok {
			highest = max(highest, n)
		}
	}
	return highest
}

// checkNumberFree refuses a draft whose number the cached KSeF rows show on another invoice of
// the seller. It makes no request: KSeF refuses a duplicate it knows about (status 440) anyway,
// this only stops the obvious case before the question. An invoice that was already sent once
// is left to KSeF's answer, because the row may be that very invoice.
func (s *session) checkNumberFree(rc *runContext, m *store.Meta) error {
	if len(m.SentSessions) > 0 {
		return nil
	}
	cache, err := ksefcache.Open(rc.Paths.DataDir, m.Env, m.Seller.NIP, s.deps.now)
	if err != nil {
		return nil
	}
	entries, err := cache.ByInvoiceNumber(m.Number)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		// KSeF's duplicate key is seller NIP, invoice kind and number; fv sends kind Vat only.
		if e.SellerNIP != m.Seller.NIP || (e.InvoiceType != "" && e.InvoiceType != "Vat") || e.InvoiceHash == m.XMLSHA256 {
			continue
		}
		return fmt.Errorf("%s is already used in KSeF by %s (issued %s); discard this draft (fv discard %s) and issue the invoice again to get the next free number",
			m.Number, e.KSeFNumber, e.IssueDate, m.Number)
	}
	return nil
}
