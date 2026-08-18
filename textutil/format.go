package textutil

import (
	"fmt"
	"strings"
)

// HumanBytes renders n as a short suffix form, the same scale used by the ops
// page for the chunk-tree size badge. It mirrors segment.HumanSize but lives in
// textutil so callers without a dependency on the segment package can still
// format raw counts.
func HumanBytes(n int64) string {
	switch {
	case n >= 1<<40:
		return fmt.Sprintf("%.2fTB", float64(n)/float64(1<<40))
	case n >= 1<<30:
		return fmt.Sprintf("%.2fGB", float64(n)/float64(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.2fMB", float64(n)/float64(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.2fKB", float64(n)/float64(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}

// CountWord renders n with a singular or plural noun, the shape the ops page
// uses for "1 blob" versus "12 blobs".
func CountWord(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}

// Percent renders a ratio as an integer percent string. The caller passes the
// numerator and denominator; a zero denominator renders as "0%".
func Percent(num, denom int64) string {
	if denom <= 0 {
		return "0%"
	}
	return fmt.Sprintf("%d%%", int(float64(num)/float64(denom)*100+0.5))
}

// Ratiod renders a ratio as a fixed-precision percentage with one decimal, for
// cases where the integer form is too coarse (dedup ratios near 1%).
func Ratiod(num, denom int64) string {
	if denom <= 0 {
		return "0.0%"
	}
	return fmt.Sprintf("%.1f%%", float64(num)/float64(denom)*100)
}

// Bar renders a progress bar of width n given a fraction in [0, 1]. Out-of-range
// fractions clamp to the ends. The filled character is '#' and the empty
// character is '-', the simplest glyphs that survive a monospace pre block.
func Bar(frac float64, n int) string {
	if n <= 0 {
		return ""
	}
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	filled := int(frac*float64(n) + 0.5)
	if filled > n {
		filled = n
	}
	return strings.Repeat("#", filled) + strings.Repeat("-", n-filled)
}

// Table aligns rows into fixed-width columns. The first row is the header. Each
// column's width is the longest cell in that column, capped at maxCell so a
// runaway digest does not blow out the page. The separator between columns is
// two spaces, matching the alignment of the recent-errors view.
func Table(rows [][]string, maxCell int) string {
	if len(rows) == 0 {
		return ""
	}
	if maxCell <= 0 {
		maxCell = 32
	}
	cols := 0
	for _, r := range rows {
		if len(r) > cols {
			cols = len(r)
		}
	}
	width := make([]int, cols)
	for _, r := range rows {
		for i, cell := range r {
			w := len(cell)
			if w > maxCell {
				w = maxCell
			}
			if w > width[i] {
				width[i] = w
			}
		}
	}
	var b strings.Builder
	for ri, r := range rows {
		for i := 0; i < cols; i++ {
			cell := ""
			if i < len(r) {
				cell = r[i]
			}
			if len(cell) > maxCell {
				cell = cell[:maxCell]
			}
			pad := width[i] - len(cell)
			if pad < 0 {
				pad = 0
			}
			b.WriteString(cell)
			if i < cols-1 {
				b.WriteString(strings.Repeat(" ", pad+2))
			}
		}
		if ri < len(rows)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// TrimLines drops empty leading and trailing lines from a multiline string and
// collapses internal runs of blank lines into one, so a generated report does
// not gain or lose spacing depending on which sections rendered.
func TrimLines(s string) string {
	lines := strings.Split(s, "\n")
	start, end := 0, len(lines)
	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	if start >= end {
		return ""
	}
	var b strings.Builder
	prevBlank := false
	for _, line := range lines[start:end] {
		blank := strings.TrimSpace(line) == ""
		if blank && prevBlank {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
		prevBlank = blank
	}
	out := b.String()
	return strings.TrimRight(out, "\n")
}

// EllipsizeMiddle keeps the first a and last b characters of s and replaces the
// middle with an ellipsis, the shape used to shorten long content addresses in
// the detail view without losing the head and tail that disambiguate them.
func EllipsizeMiddle(s string, a, b int) string {
	if a <= 0 || b <= 0 || len(s) <= a+b+1 {
		return s
	}
	return s[:a] + "…" + s[len(s)-b:]
}

// JoinNonEmpty joins non-empty parts with sep.
func JoinNonEmpty(parts []string, sep string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return strings.Join(out, sep)
}

// Singularize returns the noun without a trailing 's' when count is one, used
// to keep the ops page copy grammatical.
func Singularize(word string, count int) string {
	if count == 1 && len(word) > 0 && word[len(word)-1] == 's' {
		return word[:len(word)-1]
	}
	return word
}
