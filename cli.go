package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"
)

// option describes one "--name value" option of a command.
type option struct {
	name     string
	number   bool     // value must parse as a number
	required bool     // option must be given
	choices  []string // allowed values, when not empty
	def      string   // default value
}

// command is one subcommand with its options and positional arguments.
type command struct {
	name, help string
	options    []option
	positional []string
	run        func(a args, stdout io.Writer) (int, error)
}

// args holds the parsed values of one command line.
type args struct {
	values map[string]string
	pos    []string
}

func (a args) str(name string) string { return a.values[name] }

func (a args) num(name string) *float64 {
	s, ok := a.values[name]
	if !ok {
		return nil
	}
	v, _ := parseNumber(s) // parse already checked the value
	return &v
}

var commands = []command{
	{name: "calc", help: "calculate one case", run: runCalc, options: []option{
		{name: "material", required: true},
		{name: "power", number: true, required: true},
		{name: "speed", number: true, required: true},
		{name: "spot", number: true, required: true},
		{name: "absorptivity", number: true, required: true},
		{name: "hatch", number: true},
		{name: "layer", number: true},
		{name: "t0", number: true, def: "25"},
		{name: "materials"},
		{name: "format", choices: []string{"text", "json"}, def: "text"},
	}},
	{name: "batch", help: "calculate many cases from a CSV file", run: runBatch,
		positional: []string{"cases"}, options: []option{
			{name: "materials"},
			{name: "format", choices: []string{"text", "csv", "json"}, def: "text"},
			{name: "out"},
		}},
	{name: "materials", help: "list materials", run: runMaterials,
		options: []option{{name: "materials"}}},
	{name: "demo", help: "run the synthetic samples", run: runDemo},
}

// usageError is a command line error. It gives exit code 2.
type usageError struct {
	cmd *command
	msg string
}

func (e usageError) Error() string { return e.msg }

func usage(c *command) string {
	if c == nil {
		names := make([]string, len(commands))
		for i, c := range commands {
			names[i] = c.name
		}
		return "usage: lasermelt [-h] {" + strings.Join(names, ",") + "} ..."
	}
	parts := []string{"usage: lasermelt", c.name, "[-h]"}
	for _, o := range c.options {
		meta := strings.ToUpper(o.name)
		if len(o.choices) > 0 {
			meta = "{" + strings.Join(o.choices, ",") + "}"
		}
		if o.required {
			parts = append(parts, "--"+o.name+" "+meta)
		} else {
			parts = append(parts, "[--"+o.name+" "+meta+"]")
		}
	}
	return strings.Join(append(parts, c.positional...), " ")
}

func helpText(c *command) string {
	var b strings.Builder
	b.WriteString(usage(c) + "\n\nEducation-only laser melting calculator. " + notice + "\n")
	if c == nil {
		b.WriteString("\ncommands:\n")
		for _, c := range commands {
			fmt.Fprintf(&b, "  %-10s %s\n", c.name, c.help)
		}
	}
	return b.String()
}

// parseArgs finds the command and reads its options. errHelp means -h was given.
var errHelp = errors.New("help")

func parseArgs(argv []string) (*command, args, error) {
	if len(argv) == 0 {
		return nil, args{}, usageError{nil, "the following arguments are required: cmd"}
	}
	if argv[0] == "-h" || argv[0] == "--help" {
		return nil, args{}, errHelp
	}
	i := slices.IndexFunc(commands, func(c command) bool { return c.name == argv[0] })
	if i < 0 {
		return nil, args{}, usageError{nil, fmt.Sprintf("argument cmd: invalid choice: '%s'", argv[0])}
	}
	cmd := &commands[i]
	a := args{values: map[string]string{}}
	var extra []string
	for k := 1; k < len(argv); k++ {
		tok := argv[k]
		if tok == "-h" || tok == "--help" {
			return cmd, a, errHelp
		}
		if !strings.HasPrefix(tok, "--") {
			if len(a.pos) < len(cmd.positional) {
				a.pos = append(a.pos, tok)
			} else {
				extra = append(extra, tok)
			}
			continue
		}
		name, value, hasValue := strings.Cut(tok[2:], "=")
		j := slices.IndexFunc(cmd.options, func(o option) bool { return o.name == name })
		if j < 0 {
			extra = append(extra, tok)
			continue
		}
		opt := cmd.options[j]
		if !hasValue {
			if k+1 >= len(argv) {
				return cmd, a, usageError{cmd, "argument --" + name + ": expected one argument"}
			}
			k++
			value = argv[k]
		}
		if opt.number {
			if _, err := parseNumber(value); err != nil {
				return cmd, a, usageError{cmd, fmt.Sprintf("argument --%s: invalid float value: '%s'", name, value)}
			}
		}
		if len(opt.choices) > 0 && !slices.Contains(opt.choices, value) {
			return cmd, a, usageError{cmd, fmt.Sprintf("argument --%s: invalid choice: '%s' (choose from %s)",
				name, value, strings.Join(opt.choices, ", "))}
		}
		a.values[name] = value
	}
	var missing []string
	for _, o := range cmd.options {
		if _, ok := a.values[o.name]; !ok {
			if o.required {
				missing = append(missing, "--"+o.name)
			} else if o.def != "" {
				a.values[o.name] = o.def
			}
		}
	}
	missing = append(missing, cmd.positional[len(a.pos):]...)
	if len(missing) > 0 {
		return cmd, a, usageError{cmd, "the following arguments are required: " + strings.Join(missing, ", ")}
	}
	if len(extra) > 0 {
		return cmd, a, usageError{nil, "unrecognized arguments: " + strings.Join(extra, " ")}
	}
	return cmd, a, nil
}

// run is the whole program. It returns the exit code.
func run(argv []string, stdout, stderr io.Writer) int {
	cmd, a, err := parseArgs(argv)
	var ue usageError
	switch {
	case errors.Is(err, errHelp):
		fmt.Fprint(stdout, helpText(cmd))
		return 0
	case errors.As(err, &ue):
		prog := "lasermelt"
		if ue.cmd != nil {
			prog += " " + ue.cmd.name
		}
		fmt.Fprintf(stderr, "%s\n%s: error: %s\n", usage(ue.cmd), prog, ue.msg)
		return 2
	}
	code, err := cmd.run(a, stdout)
	if err != nil {
		fmt.Fprintf(stderr, "error: %s\n", err)
		return 2
	}
	return code
}

func render(items []evaluated, format string) string {
	switch format {
	case "json":
		return jsonReport(items)
	case "csv":
		return csvReport(items)
	}
	return textReport(items)
}

func exitCode(items []evaluated) int {
	if anyError(items) {
		return 1
	}
	return 0
}

func runCalc(a args, stdout io.Writer) (int, error) {
	cat, err := loadMaterials(a.str("materials"))
	if err != nil {
		return 0, err
	}
	c := Case{Name: "C01", Material: strings.TrimSpace(a.str("material")),
		Power: *a.num("power"), Speed: *a.num("speed"), Spot: *a.num("spot"),
		Absorptivity: *a.num("absorptivity"),
		Hatch:        a.num("hatch"), Layer: a.num("layer"), T0: a.num("t0")}
	items := []evaluated{evaluate(c, cat)}
	_, err = io.WriteString(stdout, render(items, a.str("format")))
	return exitCode(items), err
}

func runBatch(a args, stdout io.Writer) (int, error) {
	cat, err := loadMaterials(a.str("materials"))
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(a.pos[0])
	if err != nil {
		return 0, err
	}
	cases, err := readCases(data)
	if err != nil {
		return 0, err
	}
	items := make([]evaluated, len(cases))
	for i, c := range cases {
		items[i] = evaluate(c, cat)
	}
	text := render(items, a.str("format"))
	if out := a.str("out"); out != "" {
		err = os.WriteFile(out, []byte(text), 0o644)
	} else {
		_, err = io.WriteString(stdout, text)
	}
	return exitCode(items), err
}

func runMaterials(a args, stdout io.Writer) (int, error) {
	cat, err := loadMaterials(a.str("materials"))
	if err != nil {
		return 0, err
	}
	_, err = io.WriteString(stdout, materialsReport(cat))
	if len(cat.Bad) > 0 {
		return 1, err
	}
	return 0, err
}

// relTol is the demo match tolerance: expected values hold 4 significant figures.
const relTol = 1e-3

func closeTo(actual float64, haveActual bool, want *float64) bool {
	if want == nil || !haveActual {
		return want == nil && !haveActual
	}
	return math.Abs(actual-*want) <= relTol*math.Abs(*want)
}

// matches compares one result with its entry in expected.json.
func matches(e evaluated, want map[string]json.RawMessage) (bool, error) {
	if e.Result == nil {
		return false, nil
	}
	wantChecks := []string{}
	for key, raw := range want {
		if key == "checks" {
			if err := json.Unmarshal(raw, &wantChecks); err != nil {
				return false, err
			}
			continue
		}
		var w *float64
		if err := json.Unmarshal(raw, &w); err != nil {
			return false, err
		}
		v, ok := e.Result[key]
		if !closeTo(v, ok, w) {
			return false, nil
		}
	}
	return slices.Equal(checkIDs(e.Findings), wantChecks), nil
}

func runDemo(_ args, stdout io.Writer) (int, error) {
	cat, err := loadMaterials("")
	if err != nil {
		return 0, err
	}
	data, err := assets.ReadFile("samples/cases.csv")
	if err != nil {
		return 0, err
	}
	cases, err := readCases(data)
	if err != nil {
		return 0, err
	}
	raw, err := assets.ReadFile("samples/expected.json")
	if err != nil {
		return 0, err
	}
	var expected map[string]map[string]json.RawMessage
	if err := json.Unmarshal(raw, &expected); err != nil {
		return 0, err
	}
	items := make([]evaluated, len(cases))
	for i, c := range cases {
		items[i] = evaluate(c, cat)
	}
	lines := []string{textCase(items[0]), ""}
	ok := 0
	for _, e := range items {
		good, err := matches(e, expected[e.Case.Name])
		if err != nil {
			return 0, err
		}
		verdict := "MISMATCH"
		if good {
			ok++
			verdict = "OK"
		}
		ved, vedOK := e.Result["ved_J_mm3"]
		nh, nhOK := e.Result["nh"]
		lines = append(lines, fmt.Sprintf("%s  %s  VED %s J/mm^3  NH %s  expected %s",
			e.Case.Name, e.Case.Material, sig4(ved, vedOK), sig4(nh, nhOK), verdict))
	}
	lines = append(lines, fmt.Sprintf("%d case(s): %d OK, %d mismatch", len(items), ok, len(items)-ok),
		"", notice)
	_, err = io.WriteString(stdout, strings.Join(lines, "\n")+"\n")
	if ok != len(items) {
		return 1, err
	}
	return 0, err
}
