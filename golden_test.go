package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// goldenTol is the relative tolerance for full-precision numbers in JSON and CSV.
// Text reports are compared character for character.
const goldenTol = 1e-12

func normalize(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return normalize(string(b))
}

func sameNumber(a, b float64) bool {
	if a == b {
		return true
	}
	return math.Abs(a-b) <= goldenTol*math.Max(math.Abs(a), math.Abs(b))
}

// sameJSON compares two JSON texts token by token, in key order.
func sameJSON(got, want string) (bool, string) {
	dg := json.NewDecoder(strings.NewReader(got))
	dw := json.NewDecoder(strings.NewReader(want))
	dg.UseNumber()
	dw.UseNumber()
	for {
		tg, eg := dg.Token()
		tw, ew := dw.Token()
		if errors.Is(eg, io.EOF) && errors.Is(ew, io.EOF) {
			return true, ""
		}
		if eg != nil || ew != nil {
			return false, "token error"
		}
		ng, okg := tg.(json.Number)
		nw, okw := tw.(json.Number)
		if okg && okw {
			fg, _ := ng.Float64()
			fw, _ := nw.Float64()
			if !sameNumber(fg, fw) {
				return false, string(ng) + " != " + string(nw)
			}
			continue
		}
		if tg != tw {
			return false, toString(tg) + " != " + toString(tw)
		}
	}
}

func toString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// sameCSV compares cell by cell; numbers use the tolerance.
func sameCSV(got, want string) (bool, string) {
	gl, wl := strings.Split(got, "\n"), strings.Split(want, "\n")
	if len(gl) != len(wl) {
		return false, "line count"
	}
	for i := range gl {
		gc, wc := strings.Split(gl[i], ","), strings.Split(wl[i], ",")
		if len(gc) != len(wc) {
			return false, "cell count on line " + strconv.Itoa(i+1)
		}
		for j := range gc {
			if gc[j] == wc[j] {
				continue
			}
			fg, e1 := strconv.ParseFloat(gc[j], 64)
			fw, e2 := strconv.ParseFloat(wc[j], 64)
			if e1 != nil || e2 != nil || !sameNumber(fg, fw) {
				return false, gc[j] + " != " + wc[j]
			}
		}
	}
	return true, ""
}

func TestGolden(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("golden", "*", "cmd.txt"))
	if err != nil || len(dirs) < 3 {
		t.Fatalf("need 3 or more golden cases, found %d", len(dirs))
	}
	for _, cmdFile := range dirs {
		dir, _ := filepath.Abs(filepath.Dir(cmdFile))
		t.Run(filepath.Base(dir), func(t *testing.T) {
			argv := strings.Fields(readText(t, filepath.Join(dir, "cmd.txt")))
			want := readText(t, filepath.Join(dir, "expected.out"))
			wantCode, _ := strconv.Atoi(strings.TrimSpace(readText(t, filepath.Join(dir, "exit.txt"))))
			t.Chdir(dir)
			var out, errOut bytes.Buffer
			code := run(argv, &out, &errOut)
			if code != wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, wantCode, errOut.String())
			}
			got := out.String()
			var ok bool
			var why string
			switch {
			case strings.Contains(strings.Join(argv, " "), "--format json"):
				ok, why = sameJSON(got, want)
			case strings.Contains(strings.Join(argv, " "), "--format csv"):
				ok, why = sameCSV(got, want)
			default:
				ok, why = got == want, "text differs"
			}
			if !ok {
				t.Errorf("%s\n--- got ---\n%s\n--- want ---\n%s", why, got, want)
			}
		})
	}
}

// The JSON writer keeps the key order and layout of the original, not only the values.
func TestGoldenJSONLayout(t *testing.T) {
	dir, _ := filepath.Abs(filepath.Join("golden", "clean-json"))
	want := readText(t, filepath.Join(dir, "expected.out"))
	t.Chdir(dir)
	var out bytes.Buffer
	run([]string{"batch", "cases.csv", "--format", "json"}, &out, io.Discard)
	gotLines, wantLines := strings.Split(out.String(), "\n"), strings.Split(want, "\n")
	if len(gotLines) != len(wantLines) {
		t.Fatalf("got %d lines, want %d", len(gotLines), len(wantLines))
	}
	for i := range wantLines {
		gk, _, _ := strings.Cut(gotLines[i], ":")
		wk, _, _ := strings.Cut(wantLines[i], ":")
		if gk != wk {
			t.Errorf("line %d: %q, want %q", i+1, gotLines[i], wantLines[i])
		}
	}
}
