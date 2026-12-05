package main

import (
	"math"
	"testing"
)

// Expected strings come from the original runtime's format rules.
func TestFormatSig4(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{5284.441489537794, "5284."},
		{1e-4, "0.0001000"},
		{7957747.15459477, "7.958e+06"},
		{0, "0.000"},
		{math.Copysign(0, -1), "-0.000"},
		{9.9995, "9.999"},
		{99995, "1.000e+05"},
		{0.00012345, "0.0001234"},
		{1e-5, "1.000e-05"},
		{123456, "1.235e+05"},
		{1234.5, "1234."},
		{2.5, "2.500"},
		{0.025, "0.02500"},
		{math.NaN(), "nan"},
		{math.Inf(1), "inf"},
	}
	for _, tc := range tests {
		if got := sig4(tc.in, true); got != tc.want {
			t.Errorf("sig4(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if sig4(1, false) != "n/a" {
		t.Error("absent value must print n/a")
	}
}

func TestFormatPercentG(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{0.123456789, "0.123457"}, {1e6, "1e+06"}, {100000, "100000"}, {25, "25"},
		{0.35, "0.35"}, {1e-5, "1e-05"}, {1234567, "1.23457e+06"}, {9.9995, "9.9995"},
		{math.Copysign(0, -1), "-0"},
	}
	for _, tc := range tests {
		if got := percentG(tc.in); got != tc.want {
			t.Errorf("percentG(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatRepr(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{7957747.15459477, "7957747.15459477"}, {1e-4, "0.0001"}, {1e-5, "1e-05"},
		{70, "70.0"}, {1.5e16, "1.5e+16"}, {1e16, "1e+16"}, {123456, "123456.0"},
		{5.063291139240506e-06, "5.063291139240506e-06"}, {0.30000000000000004, "0.30000000000000004"},
		{math.Inf(-1), "-inf"},
	}
	for _, tc := range tests {
		if got := repr(tc.in); got != tc.want {
			t.Errorf("repr(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if jsonNumber(math.NaN()) != "NaN" || jsonNumber(math.Inf(-1)) != "-Infinity" {
		t.Error("JSON spelling of NaN or infinity is wrong")
	}
}

func TestFixed1(t *testing.T) {
	for in, want := range map[float64]string{123.456: "123.5", 200: "200.0", 9.95: "9.9", 0.05: "0.1"} {
		if got := fixed1(in); got != want {
			t.Errorf("fixed1(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestJSONStringASCII(t *testing.T) {
	in := "a\"b\\c\n" + string(rune(0xe9)) + string(rune(0x1f600)) + "<&>\x01\t\x7f"
	got := jsonString(in)
	bs := `\` // build the escapes so the source holds no escape text that tools rewrite
	want := `"a\"b\\c\n` + bs + `u00e9` + bs + `ud83d` + bs + `ude00<&>` + bs + "u0001" + bs + "t\x7f\""
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestCSVField(t *testing.T) {
	tests := map[string]string{"plain": "plain", "a,b": `"a,b"`, `q"x`: `"q""x"`, "": "", " lead": " lead"}
	for in, want := range tests {
		if got := csvField(in); got != want {
			t.Errorf("csvField(%q) = %q, want %q", in, got, want)
		}
	}
}
