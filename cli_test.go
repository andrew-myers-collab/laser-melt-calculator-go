package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func runCLI(t *testing.T, argv ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(argv, &out, &errOut)
	return code, out.String(), errOut.String()
}

func writeFile(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

var calcArgs = []string{"calc", "--material", "DEMO-STEEL-LIKE", "--power", "200", "--speed", "800",
	"--spot", "80", "--absorptivity", "0.35"}

func TestInputErrorsAndExitCodes(t *testing.T) {
	header := "case,material,power_W,speed_mm_s,spot_um,absorptivity\n"
	empty := writeFile(t, "empty.csv", "")
	badValue := writeFile(t, "bad.csv", header+"X1,DEMO-STEEL-LIKE,abc,800,80,0.3\n")
	noColumn := writeFile(t, "nocol.csv", "case,material,power_W\nX1,DEMO-STEEL-LIKE,200\n")
	notUTF8 := writeFile(t, "latin.csv", header+"X1,DEMO-\xe9,200,800,80,0.3\n")
	samples := filepath.Join("samples", "cases.csv")
	tests := []struct {
		name     string
		argv     []string
		wantCode int
		wantErr  string
	}{
		{"missing file", []string{"batch", "no-such-file.csv"}, 2, "error: "},
		{"missing materials file", []string{"materials", "--materials", "no-such.csv"}, 2, "error: "},
		{"empty file", []string{"batch", empty}, 0, ""},
		{"bad value", []string{"batch", badValue}, 2, "could not convert string to float: 'abc'"},
		{"missing column", []string{"batch", noColumn}, 2, "missing value: speed_mm_s"},
		{"file not UTF-8", []string{"batch", notUTF8}, 2, "error: "},
		{"wrong option", []string{"batch", samples, "--bogus"}, 2, "unrecognized arguments: --bogus"},
		{"wrong format", []string{"batch", samples, "--format", "xml"}, 2, "invalid choice: 'xml'"},
		{"csv not allowed for calc", append(append([]string{}, calcArgs...), "--format", "csv"), 2, "invalid choice"},
		{"bad float option", []string{"calc", "--material", "X", "--power", "abc", "--speed", "1", "--spot", "1", "--absorptivity", "0.3"}, 2, "invalid float value: 'abc'"},
		{"calc without options", []string{"calc"}, 2, "the following arguments are required: --material"},
		{"batch without file", []string{"batch"}, 2, "required: cases"},
		{"option without value", []string{"batch", samples, "--format"}, 2, "expected one argument"},
		{"unknown command", []string{"frob"}, 2, "invalid choice: 'frob'"},
		{"no command", nil, 2, "required: cmd"},
		{"help", []string{"--help"}, 0, ""},
		{"command help", []string{"calc", "-h"}, 0, ""},
		{"clean samples", []string{"batch", samples}, 0, ""},
		{"defect samples", []string{"batch", filepath.Join("samples", "defects.csv")}, 1, ""},
		{"unknown material in calc", []string{"calc", "--material", "NOPE", "--power", "1", "--speed", "1", "--spot", "1", "--absorptivity", "0.3"}, 1, ""},
		{"option with equals sign", []string{"batch", samples, "--format=csv"}, 0, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := runCLI(t, tc.argv...)
			if code != tc.wantCode {
				t.Errorf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stderr %q does not contain %q", errOut, tc.wantErr)
			}
		})
	}
}

func TestEmptyFilePrintsNoticeOnly(t *testing.T) {
	_, out, _ := runCLI(t, "batch", writeFile(t, "e.csv", ""))
	if out != "\n\n"+notice+"\n" {
		t.Errorf("got %q", out)
	}
}

func TestEveryFormatEndsWithNotice(t *testing.T) {
	samples := filepath.Join("samples", "cases.csv")
	for _, format := range []string{"text", "csv", "json"} {
		_, out, _ := runCLI(t, "batch", samples, "--format", format)
		if !strings.Contains(out, notice) {
			t.Errorf("%s output has no notice", format)
		}
	}
	_, out, _ := runCLI(t, append(append([]string{}, calcArgs...), "--format", "json")...)
	var doc struct{ Notice string }
	if err := json.Unmarshal([]byte(out), &doc); err != nil || doc.Notice != notice {
		t.Errorf("calc JSON notice %q, err %v", doc.Notice, err)
	}
}

func TestCalcNAPathAndHeader(t *testing.T) {
	code, out, _ := runCLI(t, calcArgs...)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.HasPrefix(out, "CASE C01  DEMO-STEEL-LIKE  P 200.0 W  v 800.0 mm/s  d 80.0 um  A 0.35\n") {
		t.Errorf("header: %q", strings.SplitN(out, "\n", 2)[0])
	}
	for _, re := range []string{`volumetric_energy_density\s+n/a`, `areal_energy_density\s+n/a`} {
		if !regexp.MustCompile(re).MatchString(out) {
			t.Errorf("no match for %s", re)
		}
	}
}

func TestBatchOutWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	code, out, _ := runCLI(t, "batch", filepath.Join("samples", "cases.csv"), "--format", "json", "--out", path)
	if code != 0 || out != "" {
		t.Fatalf("exit %d, stdout %q", code, out)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Results []map[string]any }
	if err := json.Unmarshal(data, &doc); err != nil || len(doc.Results) != 6 {
		t.Errorf("results %d, err %v", len(doc.Results), err)
	}
}

func TestDemo(t *testing.T) {
	code, out, _ := runCLI(t, "demo")
	if code != 0 {
		t.Fatalf("demo exit %d", code)
	}
	for _, want := range []string{
		"6 case(s): 6 OK, 0 mismatch",
		"C01  DEMO-STEEL-LIKE  VED 83.33 J/mm^3  NH 13.98  expected OK",
		"C06  DEMO-TI-LIKE  VED n/a J/mm^3  NH 20.66  expected OK",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("demo output has no %q", want)
		}
	}
	if !strings.HasSuffix(strings.TrimRight(out, "\n"), notice) {
		t.Error("demo must end with the notice")
	}
}

func TestDemoMismatchCounts(t *testing.T) {
	e := evaluate(c01(), defaultCatalog(t))
	wantClose := map[string]json.RawMessage{"nh": json.RawMessage("13.98")}
	wantFar := map[string]json.RawMessage{"nh": json.RawMessage("14.5")}
	wantChecks := map[string]json.RawMessage{"checks": json.RawMessage(`["IN010"]`)}
	for name, tc := range map[string]struct {
		want map[string]json.RawMessage
		ok   bool
	}{"close": {wantClose, true}, "far": {wantFar, false}, "checks differ": {wantChecks, false}} {
		if got, err := matches(e, tc.want); err != nil || got != tc.ok {
			t.Errorf("%s: got %v, err %v", name, got, err)
		}
	}
}

func TestReadmeStartsWithWarning(t *testing.T) {
	text := readText(t, "README.md")
	want := "> **WARNING:** This is a teaching calculator. It gives no laser settings and no " +
		"safety clearance. Laser\n> melting uses Class 4 lasers that cause eye and skin " +
		"injury and fire. Use a laser only under your site's\n> laser safety program and " +
		"a qualified laser safety officer."
	if !strings.HasPrefix(text, want) {
		t.Error("README must start with the WARNING of the original")
	}
	for _, section := range []string{"\n# laser-melt-calculator-go\n", "## Differences from the original", "All data is synthetic."} {
		if !strings.Contains(text, section) {
			t.Errorf("README has no %q", section)
		}
	}
}

// sourceFiles are the program files (not tests), the README, and the data.
func sourceFiles(t *testing.T) []string {
	files, _ := filepath.Glob("*.go")
	var out []string
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			out = append(out, f)
		}
	}
	return append(out, "README.md", filepath.Join("data", "materials.csv"))
}

func TestNoBannedPhrase(t *testing.T) {
	banned := []string{"recommended settings", "safe to", "certified", "compliant", "approved",
		"guaranteed", "optimal parameters"}
	for _, f := range sourceFiles(t) {
		text := strings.ToLower(readText(t, f))
		for _, phrase := range banned {
			if strings.Contains(text, phrase) {
				t.Errorf("%q in %s", phrase, f)
			}
		}
	}
}

func TestNoInverseSolve(t *testing.T) {
	re := regexp.MustCompile(`func (solve|required|recommend|target)\w*`)
	for _, f := range sourceFiles(t) {
		if re.MatchString(readText(t, f)) {
			t.Errorf("inverse solve function in %s", f)
		}
	}
}
