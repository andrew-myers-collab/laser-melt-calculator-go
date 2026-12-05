package main

import (
	"fmt"
	"strings"
)

// notice ends every output format.
const notice = "Education only. Not machine settings. Not a safety clearance."

// quantity is one report row: result key, printed name, print unit.
type quantity struct{ Key, Name, Unit string }

// quantities fixes the order of rows, JSON keys, and CSV columns.
var quantities = []quantity{
	{"alpha_m2_s", "thermal_diffusivity", "m^2/s"},
	{"t_i_s", "interaction_time", "s"},
	{"tau_s", "thermal_time_constant", "s"},
	{"ti_over_tau", "t_i/tau", "-"},
	{"l_d_um", "diffusion_length", "um"},
	{"pe", "peclet_number", "-"},
	{"p_abs_W", "absorbed_power", "W"},
	{"i0_W_cm2", "peak_intensity", "W/cm^2"},
	{"i0_MW_cm2", "peak_intensity", "MW/cm^2"},
	{"i_mean_W_cm2", "mean_intensity", "W/cm^2"},
	{"e_line_J_mm", "line_energy", "J/mm"},
	{"e_track_J_mm2", "track_fluence", "J/mm^2"},
	{"e_areal_J_mm2", "areal_energy_density", "J/mm^2"},
	{"ved_J_mm3", "volumetric_energy_density", "J/mm^3"},
	{"h_m_J_mm3", "melt_enthalpy", "J/mm^3"},
	{"r_m", "melt_energy_ratio", "-"},
	{"nh", "normalized_enthalpy", "-"},
}

func checkIDs(fs []Finding) []string {
	ids := make([]string, len(fs))
	for i, f := range fs {
		ids[i] = f.ID
	}
	return ids
}

func headerLine(c Case) string {
	return fmt.Sprintf("CASE %s  %s  P %s W  v %s mm/s  d %s um  A %s",
		c.Name, c.Material, fixed1(c.Power), fixed1(c.Speed), fixed1(c.Spot),
		percentG(c.Absorptivity))
}

// textCase is the text block of one case, without a final line break.
func textCase(e evaluated) string {
	lines := []string{headerLine(e.Case)}
	for _, f := range e.Findings {
		lines = append(lines, fmt.Sprintf("CHECK %s %s: %s", f.ID, f.Level, f.Message))
	}
	if e.Result != nil {
		for _, q := range quantities {
			v, ok := e.Result[q.Key]
			lines = append(lines, fmt.Sprintf("%-28s%12s  %s", q.Name, sig4(v, ok), q.Unit))
		}
	}
	return strings.Join(lines, "\n")
}

func textReport(items []evaluated) string {
	blocks := make([]string, len(items))
	for i, e := range items {
		blocks[i] = textCase(e)
	}
	return strings.Join(blocks, "\n\n") + "\n\n" + notice + "\n"
}

// jsonReport writes the report with two-space indent and a fixed key order.
func jsonReport(items []evaluated) string {
	var b strings.Builder
	b.WriteString("{\n  \"results\": [")
	for i, e := range items {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n    {\n")
		fmt.Fprintf(&b, "      \"case\": %s,\n", jsonString(e.Case.Name))
		fmt.Fprintf(&b, "      \"material\": %s,\n", jsonString(e.Case.Material))
		for _, q := range quantities {
			val := "null"
			if v, ok := e.Result[q.Key]; ok {
				val = jsonNumber(v)
			}
			fmt.Fprintf(&b, "      %s: %s,\n", jsonString(q.Key), val)
		}
		b.WriteString("      \"checks\": [")
		for j, id := range checkIDs(e.Findings) {
			if j > 0 {
				b.WriteString(",")
			}
			b.WriteString("\n        " + jsonString(id))
		}
		if len(e.Findings) > 0 {
			b.WriteString("\n      ")
		}
		b.WriteString("]\n    }")
	}
	if len(items) > 0 {
		b.WriteString("\n  ")
	}
	b.WriteString("],\n  \"notice\": " + jsonString(notice) + "\n}\n")
	return b.String()
}

// csvReport gives one row per case. A blocked case has empty value cells.
func csvReport(items []evaluated) string {
	var b strings.Builder
	head := []string{"case", "material"}
	for _, q := range quantities {
		head = append(head, q.Key)
	}
	b.WriteString(strings.Join(append(head, "checks"), ",") + "\n")
	for _, e := range items {
		row := []string{csvField(e.Case.Name), csvField(e.Case.Material)}
		for _, q := range quantities {
			cell := ""
			if e.Result != nil {
				cell = "n/a"
				if v, ok := e.Result[q.Key]; ok {
					cell = repr(v)
				}
			}
			row = append(row, cell)
		}
		row = append(row, csvField(strings.Join(checkIDs(e.Findings), ";")))
		b.WriteString(strings.Join(row, ",") + "\n")
	}
	b.WriteString("# " + notice + "\n")
	return b.String()
}

// materialsReport lists the valid rows, then one IN006 line per invalid row.
func materialsReport(cat Catalog) string {
	lines := []string{fmt.Sprintf("%-20s %8s %8s %8s %8s %10s  %s",
		"name", "rho", "cp", "k", "Tm_C", "Lf", "note")}
	for _, name := range cat.order {
		m := cat.Good[name]
		lines = append(lines, fmt.Sprintf("%-20s %8s %8s %8s %8s %10s  %s",
			m.Name, percentG(m.Density), percentG(m.Cp), percentG(m.K),
			percentG(m.TMelt), percentG(m.Latent), m.Note))
	}
	for _, name := range cat.badOrder {
		lines = append(lines, fmt.Sprintf("CHECK IN006 error: %s: %s", name, cat.Bad[name]))
	}
	return strings.Join(lines, "\n") + "\n\n" + notice + "\n"
}
