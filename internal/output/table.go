package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"healcheck/internal/checker"
)

func PrintTable(w io.Writer, results []checker.Result) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	fmt.Fprintln(tw, "STATUS\tCODE\tTIME\tURL")

	for _, r := range results {
		status := string(r.Status)
		code := "---"
		dur := "---"

		if r.StatusCode > 0 {
			code = fmt.Sprintf("%d", r.StatusCode)
		}

		if r.Duration > 0 {
			dur = r.Duration.Round(1_000_000).String() // round to ms
		}

		if r.Error != "" && r.StatusCode == 0 {
			dur = r.Error
			// Truncate long error messages
			if len(dur) > 40 {
				dur = dur[:37] + "..."
			}
		}

		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", status, code, dur, r.URL)
	}

	tw.Flush()

	// Summary
	up, down, invalid := 0, 0, 0
	for _, r := range results {
		switch r.Status {
		case checker.StatusUp:
			up++
		case checker.StatusDown:
			down++
		case checker.StatusInvalid:
			invalid++
		}
	}

	fmt.Fprintf(w, "\n%d up, %d down, %d invalid out of %d total\n", up, down, invalid, len(results))
}
