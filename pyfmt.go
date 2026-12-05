package main

// Number and string formats that give the same text as the original reports.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func special(x float64) (string, bool) {
	switch {
	case math.IsNaN(x):
		return "nan", true
	case math.IsInf(x, 1):
		return "inf", true
	case math.IsInf(x, -1):
		return "-inf", true
	}
	return "", false
}

// formatG formats x with prec significant figures in the "g" style:
// exponent form when the exponent is < -4 or >= prec.
// alt keeps trailing zeros and the decimal point ("#" flag).
func formatG(x float64, prec int, alt bool) string {
	if s, ok := special(x); ok {
		return s
	}
	s := strconv.FormatFloat(x, 'e', prec-1, 64)
	exp, _ := strconv.Atoi(s[strings.IndexByte(s, 'e')+1:])
	if exp >= -4 && exp < prec {
		s = strconv.FormatFloat(x, 'f', prec-1-exp, 64)
	}
	mant, tail := s, ""
	if i := strings.IndexByte(s, 'e'); i >= 0 {
		mant, tail = s[:i], s[i:]
	}
	if alt {
		if !strings.Contains(mant, ".") {
			mant += "."
		}
	} else if strings.Contains(mant, ".") {
		mant = strings.TrimRight(strings.TrimRight(mant, "0"), ".")
	}
	return mant + tail
}

// sig4 prints 4 significant figures; an absent value prints n/a.
func sig4(x float64, ok bool) string {
	if !ok {
		return "n/a"
	}
	return formatG(x, 4, true)
}

// percentG matches the "%g" conversion (6 significant figures, no trailing zeros).
func percentG(x float64) string { return formatG(x, 6, false) }

// fixed1 matches "%.1f".
func fixed1(x float64) string {
	if s, ok := special(x); ok {
		return s
	}
	return strconv.FormatFloat(x, 'f', 1, 64)
}

// repr gives the shortest text that reads back to the same float,
// with ".0" on whole numbers and exponent form outside 1e-4 <= |x| < 1e16.
func repr(x float64) string {
	if s, ok := special(x); ok {
		return s
	}
	s := strconv.FormatFloat(x, 'e', -1, 64)
	exp, _ := strconv.Atoi(s[strings.IndexByte(s, 'e')+1:])
	if exp < -4 || exp >= 16 {
		return s
	}
	s = strconv.FormatFloat(x, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// jsonNumber is repr, with the JSON spellings for NaN and infinity.
func jsonNumber(x float64) string {
	switch {
	case math.IsNaN(x):
		return "NaN"
	case math.IsInf(x, 1):
		return "Infinity"
	case math.IsInf(x, -1):
		return "-Infinity"
	}
	return repr(x)
}

// jsonString quotes s with ASCII-only output.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			switch {
			case r < 0x20 || (r > 0x7f && r < 0x10000):
				fmt.Fprintf(&b, `\u%04x`, r)
			case r >= 0x10000:
				r -= 0x10000
				fmt.Fprintf(&b, `\u%04x\u%04x`, 0xd800+(r>>10), 0xdc00+(r&0x3ff))
			default:
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// csvField quotes a field only when it holds a comma, a quote, or a line break.
func csvField(s string) string {
	if strings.ContainsAny(s, ",\"\r\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}
