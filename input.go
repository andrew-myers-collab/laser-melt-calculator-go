package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Case is one set of beam and process data in user units.
type Case struct {
	Name         string
	Material     string
	Power        float64  // W
	Speed        float64  // mm/s
	Spot         float64  // 1/e^2 diameter, um
	Absorptivity float64  // 0..1
	Hatch        *float64 // um, nil when not given
	Layer        *float64 // um, nil when not given
	T0           *float64 // C, nil means 25 C
}

func (c Case) t0() float64 {
	if c.T0 == nil {
		return defaultT0
	}
	return *c.T0
}

// Material holds the constant properties of one material row.
type Material struct {
	Name    string
	Density float64 // kg/m^3
	Cp      float64 // J/(kg K)
	K       float64 // W/(m K)
	TMelt   float64 // C
	Latent  float64 // J/kg
	Note    string
}

// Catalog holds the valid rows and the rows that fail IN006, in file order.
type Catalog struct {
	Good     map[string]Material
	Bad      map[string]string
	order    []string
	badOrder []string
}

var (
	requiredCols = []string{"power_W", "speed_mm_s", "spot_um", "absorptivity"}
	materialCols = []string{"density_kg_m3", "cp_J_kgK", "k_W_mK", "t_melt_C", "latent_J_kg"}
)

// parseNumber reads a decimal number. Surrounding space is allowed.
func parseNumber(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	v, err := strconv.ParseFloat(s, 64)
	// Hex floats are valid Go but not valid input here.
	if err != nil || strings.ContainsAny(s, "xX") {
		return 0, fmt.Errorf("could not convert string to float: '%s'", raw)
	}
	return v, nil
}

// optional returns nil for an empty or absent field.
func optional(row map[string]string, key string) (*float64, error) {
	raw := row[key]
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	v, err := parseNumber(raw)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// parseCase builds a Case from the string fields of one row.
func parseCase(row map[string]string) (Case, error) {
	c := Case{Name: "CASE", Material: strings.TrimSpace(row["material"])}
	if name := row["case"]; name != "" {
		c.Name = strings.TrimSpace(name)
	}
	targets := []*float64{&c.Power, &c.Speed, &c.Spot, &c.Absorptivity}
	for i, key := range requiredCols {
		v, err := optional(row, key)
		if err != nil {
			return c, err
		}
		if v == nil {
			return c, errors.New("missing value: " + key)
		}
		*targets[i] = *v
	}
	var err error
	if c.Hatch, err = optional(row, "hatch_um"); err != nil {
		return c, err
	}
	if c.Layer, err = optional(row, "layer_um"); err != nil {
		return c, err
	}
	if c.T0, err = optional(row, "t0_C"); err != nil {
		return c, err
	}
	return c, nil
}

// readRows reads a CSV file with a header line into one map per row.
func readRows(data []byte) ([]map[string]string, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("file is not valid UTF-8")
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	header, err := r.Read()
	if err == io.EOF {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rows []map[string]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		row := map[string]string{}
		for i, key := range header {
			if i < len(rec) {
				row[key] = rec[i]
			}
		}
		rows = append(rows, row)
	}
}

func readCases(data []byte) ([]Case, error) {
	rows, err := readRows(data)
	if err != nil {
		return nil, err
	}
	cases := make([]Case, 0, len(rows))
	for _, row := range rows {
		c, err := parseCase(row)
		if err != nil {
			return nil, err
		}
		cases = append(cases, c)
	}
	return cases, nil
}

// loadMaterials reads a materials file, or the embedded file when path is "".
// A row with a missing value, a bad number, or a value <= 0 goes to Bad (IN006).
func loadMaterials(path string) (Catalog, error) {
	var data []byte
	var err error
	if path == "" {
		data, err = assets.ReadFile("data/materials.csv")
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return Catalog{}, err
	}
	rows, err := readRows(data)
	if err != nil {
		return Catalog{}, err
	}
	cat := Catalog{Good: map[string]Material{}, Bad: map[string]string{}}
	for _, row := range rows {
		name := strings.TrimSpace(row["name"])
		if name == "" {
			continue
		}
		m, problem := parseMaterial(name, row)
		if problem != "" {
			if _, seen := cat.Bad[name]; !seen {
				cat.badOrder = append(cat.badOrder, name)
			}
			cat.Bad[name] = problem
			continue
		}
		if _, seen := cat.Good[name]; !seen {
			cat.order = append(cat.order, name)
		}
		cat.Good[name] = m
	}
	return cat, nil
}

func parseMaterial(name string, row map[string]string) (Material, string) {
	m := Material{Name: name, Note: strings.TrimSpace(row["note"])}
	targets := []*float64{&m.Density, &m.Cp, &m.K, &m.TMelt, &m.Latent}
	for i, col := range materialCols {
		raw := row[col]
		if strings.TrimSpace(raw) == "" {
			return m, "missing column or value: " + col
		}
		v, err := parseNumber(raw)
		if err != nil {
			return m, "not a number in " + col + ": " + raw
		}
		if !(v > 0) {
			return m, col + " must be greater than 0"
		}
		*targets[i] = v
	}
	return m, ""
}
