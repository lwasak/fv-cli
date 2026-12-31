package numbering

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lwasak/fv-cli/internal/validate"
)

// SeqOf reads the sequence number out of number when pattern could have produced it in the
// counter period of issue; ok is false for any other number. It is the reverse of Render: the
// parts that name the period must match it, the rest (such as the day) may be any digits.
func SeqOf(pattern string, r Reset, issue time.Time, number string) (seq int, ok bool) {
	if validate.NumberingPattern(pattern) != nil {
		return 0, false
	}
	var re strings.Builder
	re.WriteString("^")
	for i := 0; i < len(pattern); {
		if pattern[i] != '{' {
			re.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
			i++
			continue
		}
		end := strings.IndexByte(pattern[i:], '}')
		tok := pattern[i+1 : i+end]
		i += end + 1
		switch {
		case tok == "YYYY" && r != ResetNever:
			fmt.Fprintf(&re, "%04d", issue.Year())
		case tok == "YYYY":
			re.WriteString(`\d{4}`)
		case tok == "YY" && r != ResetNever:
			fmt.Fprintf(&re, "%02d", issue.Year()%100)
		case tok == "MM" && r == ResetMonthly:
			fmt.Fprintf(&re, "%02d", int(issue.Month()))
		case tok == "YY" || tok == "MM" || tok == "DD":
			re.WriteString(`\d{2}`)
		case tok == "SEQ":
			re.WriteString(`(\d{1,9})`)
		default: // SEQ:n, validated above
			fmt.Fprintf(&re, `(\d{%c,9})`, tok[4])
		}
	}
	re.WriteString("$")
	m := regexp.MustCompile(re.String()).FindStringSubmatch(number)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil && n > 0
}

// PeriodRange is the range of issue dates (YYYY-MM-DD, inclusive) to look at for numbers of
// the counter period of issue. A counter that never resets has no bounds, so the last year
// before issue is used.
func PeriodRange(r Reset, issue time.Time) (from, to string) {
	const layout = "2006-01-02"
	y, m := issue.Year(), issue.Month()
	switch r {
	case ResetMonthly:
		return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC).Format(layout), time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Format(layout)
	case ResetYearly:
		return fmt.Sprintf("%04d-01-01", y), fmt.Sprintf("%04d-12-31", y)
	}
	return issue.AddDate(0, 0, -365).Format(layout), issue.Format(layout)
}
