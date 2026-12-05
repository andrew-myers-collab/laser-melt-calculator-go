package main

// Finding is the result of one input check (IN001 to IN010).
type Finding struct {
	ID      string
	Level   string // error, warning, or info
	Message string
}

func hasError(fs []Finding) bool {
	for _, f := range fs {
		if f.Level == "error" {
			return true
		}
	}
	return false
}

// checkCase runs the input checks in rule order. An error blocks the results.
func checkCase(c Case, cat Catalog) []Finding {
	var out []Finding
	add := func(id, level, msg string) { out = append(out, Finding{id, level, msg}) }

	mat, known := cat.Good[c.Material]
	if problem, bad := cat.Bad[c.Material]; bad {
		add("IN006", "error", "material row invalid: "+problem)
	} else if !known {
		add("IN001", "error", "material not in materials file: "+c.Material)
	}
	p, v, d := c.Power, c.Speed, c.Spot
	if !(p > 0 && v > 0 && d > 0) {
		add("IN002", "error", "power, speed, and spot must be greater than 0")
	}
	a := c.Absorptivity
	aOK := a > 0 && a <= 1
	if !aOK {
		add("IN003", "error", "absorptivity must be in (0, 1]")
	}
	t0 := c.t0()
	tOK := known && mat.TMelt > t0
	if known && !tOK {
		add("IN004", "error", "melt temperature must be above T0")
	}
	if (c.Hatch != nil && *c.Hatch <= 0) || (c.Layer != nil && *c.Layer <= 0) {
		add("IN005", "error", "hatch and layer must be greater than 0")
	}
	if (c.Hatch == nil) != (c.Layer == nil) {
		add("IN007", "warning", "only one of hatch and layer given; VED is n/a")
	}
	if aOK && (a > 0.95 || a < 0.02) {
		add("IN008", "warning", "absorptivity outside the usual range for metals; check the source")
	}
	if (d > 0 && (d < 10 || d > 2000)) || v > 10000 {
		add("IN009", "warning", "spot or speed outside the range the README discusses")
	}
	if tOK && t0 >= 0.5*mat.TMelt {
		add("IN010", "info", "preheat case; constant properties are less valid")
	}
	return out
}

// evaluate checks one case and computes it when no error fired.
type evaluated struct {
	Case     Case
	Result   Result // nil when an error check fired
	Findings []Finding
}

func evaluate(c Case, cat Catalog) evaluated {
	e := evaluated{Case: c, Findings: checkCase(c, cat)}
	if !hasError(e.Findings) {
		e.Result = compute(c, cat.Good[c.Material])
	}
	return e
}

func anyError(items []evaluated) bool {
	for _, it := range items {
		if hasError(it.Findings) {
			return true
		}
	}
	return false
}
