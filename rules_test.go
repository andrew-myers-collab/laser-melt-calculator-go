package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func ptr(v float64) *float64 { return &v }

// c01 is the first sample case.
func c01() Case {
	return Case{Name: "C01", Material: "DEMO-STEEL-LIKE", Power: 200, Speed: 800, Spot: 80,
		Absorptivity: 0.35, Hatch: ptr(100), Layer: ptr(30), T0: ptr(25)}
}

var steel = Material{Name: "DEMO-STEEL-LIKE", Density: 7900, Cp: 500, K: 20, TMelt: 1430, Latent: 270000}

func defaultCatalog(t *testing.T) Catalog {
	t.Helper()
	cat, err := loadMaterials("")
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

// round4 rounds to 4 significant figures.
func round4(x float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'e', 3, 64), 64)
	return v
}

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-12*math.Max(math.Abs(a), math.Abs(b)) }

func TestFormulas(t *testing.T) {
	alpha := diffusivity(20, 7900, 500)
	w := 40e-6
	tests := []struct {
		name      string
		got, want float64
	}{
		{"rule 1 diffusivity", alpha, 20.0 / (7900 * 500)},
		{"rule 2 interaction time", interactionTime(80e-6, 0.8), 1e-4},
		{"rule 3 time constant", timeConstant(w, alpha), w * w / (4 * alpha)},
		{"rule 4 diffusion length", diffusionLength(alpha, 1e-4), math.Sqrt(4 * alpha * 1e-4)},
		{"rule 5 peclet", peclet(0.8, w, alpha), 0.8 * w / alpha},
		{"rule 6 absorbed power", absorbedPower(0.35, 200), 70},
		{"rule 7 peak intensity", peakIntensity(200, w), 2 * 200 / (math.Pi * w * w)},
		{"rule 7 mean intensity", meanIntensity(200, w), (1 - math.Exp(-2)) * 200 / (math.Pi * w * w)},
		{"rule 8 line energy", lineEnergy(200, 0.8), 250},
		{"rule 8 track fluence", trackFluence(200, 0.8, 80e-6), 200 / (0.8 * 80e-6)},
		{"rule 9 areal energy", arealEnergy(200, 0.8, 100e-6), 200 / (0.8 * 100e-6)},
		{"rule 10 VED", volumetricEnergy(200, 0.8, 100e-6, 30e-6), 200 / (0.8 * 100e-6 * 30e-6)},
		{"rule 11 melt enthalpy", meltEnthalpy(7900, 500, 1430, 25, 270000), 7900 * (500*1405 + 270000.0)},
		{"rule 12 sensible enthalpy", sensibleEnthalpy(7900, 500, 1430, 25), 7900 * 500 * 1405.0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !near(tc.got, tc.want) {
				t.Errorf("got %v, want %v", tc.got, tc.want)
			}
		})
	}
}

// The typed values of C01 in samples/expected.json hold 4 significant figures.
func TestComputeC01MatchesExpected(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("samples", "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var exp map[string]json.RawMessage
	var c01Want map[string]*float64
	if err := json.Unmarshal(raw, &exp); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(exp["C01"], &c01Want); err != nil || len(c01Want) != 13 {
		t.Fatalf("C01 entry: %v (%d values)", err, len(c01Want))
	}
	r := compute(c01(), steel)
	for key, want := range c01Want {
		if got := round4(r[key]); !near(got, *want) {
			t.Errorf("%s = %v (rounded %v), want %v", key, r[key], got, *want)
		}
	}
}

func TestComputeWithoutHatchOrLayer(t *testing.T) {
	tests := []struct {
		name         string
		hatch, layer *float64
		absent       []string
	}{
		{"neither", nil, nil, []string{"e_areal_J_mm2", "ved_J_mm3", "r_m"}},
		{"hatch only", ptr(100), nil, []string{"ved_J_mm3", "r_m"}},
		{"both", ptr(100), ptr(30), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := c01()
			c.Hatch, c.Layer = tc.hatch, tc.layer
			r := compute(c, steel)
			for _, q := range quantities {
				_, ok := r[q.Key]
				if ok == slices.Contains(tc.absent, q.Key) {
					t.Errorf("%s present = %v", q.Key, ok)
				}
			}
		})
	}
}

func TestT0DefaultsTo25(t *testing.T) {
	a, b := c01(), c01()
	b.T0 = nil
	if compute(a, steel)["h_m_J_mm3"] != compute(b, steel)["h_m_J_mm3"] {
		t.Error("a missing T0 must equal 25 C")
	}
}

func ids(fs []Finding) []string { return checkIDs(fs) }

func TestChecksFireAndDoNotFire(t *testing.T) {
	cat := defaultCatalog(t)
	badCat := Catalog{Good: map[string]Material{}, Bad: map[string]string{"DEMO-STEEL-LIKE": "cp_J_kgK must be greater than 0"}}
	tests := []struct {
		name string
		edit func(*Case)
		cat  *Catalog
		want []string
	}{
		{"clean C01", func(c *Case) {}, nil, nil},
		{"IN001 unknown material", func(c *Case) { c.Material = "DEMO-UNKNOWN" }, nil, []string{"IN001"}},
		{"IN002 zero speed", func(c *Case) { c.Speed = 0 }, nil, []string{"IN002"}},
		{"IN002 negative power", func(c *Case) { c.Power = -1 }, nil, []string{"IN002"}},
		{"IN002 NaN spot", func(c *Case) { c.Spot = math.NaN() }, nil, []string{"IN002"}},
		{"IN003 above 1", func(c *Case) { c.Absorptivity = 1.2 }, nil, []string{"IN003"}},
		{"IN003 zero", func(c *Case) { c.Absorptivity = 0 }, nil, []string{"IN003"}},
		{"IN003 not at 1", func(c *Case) { c.Absorptivity = 1 }, nil, []string{"IN008"}},
		{"IN004 T0 above melt", func(c *Case) { c.T0 = ptr(2000) }, nil, []string{"IN004"}},
		{"IN004 T0 equal melt", func(c *Case) { c.T0 = ptr(1430) }, nil, []string{"IN004"}},
		{"IN005 negative hatch", func(c *Case) { c.Hatch = ptr(-5) }, nil, []string{"IN005"}},
		{"IN005 zero layer", func(c *Case) { c.Layer = ptr(0) }, nil, []string{"IN005"}},
		{"IN006 invalid row", func(c *Case) {}, &badCat, []string{"IN006"}},
		{"IN007 hatch only", func(c *Case) { c.Layer = nil }, nil, []string{"IN007"}},
		{"IN007 neither does not fire", func(c *Case) { c.Hatch, c.Layer = nil, nil }, nil, nil},
		{"IN008 high", func(c *Case) { c.Absorptivity = 0.99 }, nil, []string{"IN008"}},
		{"IN008 low", func(c *Case) { c.Absorptivity = 0.01 }, nil, []string{"IN008"}},
		{"IN008 edge 0.95 does not fire", func(c *Case) { c.Absorptivity = 0.95 }, nil, nil},
		{"IN009 small spot", func(c *Case) { c.Spot = 5 }, nil, []string{"IN009"}},
		{"IN009 large spot", func(c *Case) { c.Spot = 2500 }, nil, []string{"IN009"}},
		{"IN009 fast", func(c *Case) { c.Speed = 12000 }, nil, []string{"IN009"}},
		{"IN009 edge 10 um does not fire", func(c *Case) { c.Spot = 10 }, nil, nil},
		{"IN010 preheat", func(c *Case) { c.T0 = ptr(800) }, nil, []string{"IN010"}},
		{"IN010 edge half melt", func(c *Case) { c.T0 = ptr(715) }, nil, []string{"IN010"}},
		{"many in rule order", func(c *Case) { c.Power, c.Absorptivity, c.Hatch = 0, 1.5, nil }, nil,
			[]string{"IN002", "IN003", "IN007"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := c01()
			tc.edit(&c)
			use := cat
			if tc.cat != nil {
				use = *tc.cat
			}
			if got := ids(checkCase(c, use)); !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckLevels(t *testing.T) {
	c := c01()
	c.Hatch, c.T0 = nil, ptr(800)
	levels := map[string]string{}
	for _, f := range checkCase(c, defaultCatalog(t)) {
		levels[f.ID] = f.Level
	}
	if levels["IN007"] != "warning" || levels["IN010"] != "info" {
		t.Errorf("levels %v", levels)
	}
}

func TestErrorBlocksResultsWarningDoesNot(t *testing.T) {
	cat := defaultCatalog(t)
	bad := c01()
	bad.Absorptivity = 2
	if evaluate(bad, cat).Result != nil {
		t.Error("an error check must block the results")
	}
	warn := c01()
	warn.Absorptivity = 0.99
	if evaluate(warn, cat).Result == nil {
		t.Error("a warning must not block the results")
	}
}

func TestSampleCasesFireNoCheck(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("samples", "cases.csv"))
	if err != nil {
		t.Fatal(err)
	}
	cases, err := readCases(data)
	if err != nil {
		t.Fatal(err)
	}
	cat := defaultCatalog(t)
	for _, c := range cases {
		if got := ids(checkCase(c, cat)); len(got) != 0 {
			t.Errorf("%s: %v", c.Name, got)
		}
	}
}

func TestDefectSamplesMatchExpected(t *testing.T) {
	data, _ := os.ReadFile(filepath.Join("samples", "defects.csv"))
	raw, _ := os.ReadFile(filepath.Join("samples", "expected.json"))
	var exp map[string]struct{ Checks []string }
	if err := json.Unmarshal(raw, &exp); err != nil {
		t.Fatal(err)
	}
	cases, err := readCases(data)
	if err != nil || len(cases) != 7 {
		t.Fatalf("read defects: %v (%d cases)", err, len(cases))
	}
	cat := defaultCatalog(t)
	for _, c := range cases {
		if got := ids(checkCase(c, cat)); !slices.Equal(got, exp[c.Name].Checks) {
			t.Errorf("%s: got %v, want %v", c.Name, got, exp[c.Name].Checks)
		}
	}
}

func TestLoadMaterialsIN006(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.csv")
	text := "name,density_kg_m3,cp_J_kgK,k_W_mK,t_melt_C,latent_J_kg,note\n" +
		"X,7000,0,20,1400,1000,zero cp\nY,7000,500,,1400,1000,missing k\n" +
		"W,7000,abc,20,1400,1000,text\nZ,7000,500,20,1400,1000,ok\n,1,1,1,1,1,no name\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	cat, err := loadMaterials(path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cat.badOrder, []string{"X", "Y", "W"}) || !slices.Equal(cat.order, []string{"Z"}) {
		t.Errorf("bad %v good %v", cat.badOrder, cat.order)
	}
	want := map[string]string{
		"X": "cp_J_kgK must be greater than 0",
		"Y": "missing column or value: k_W_mK",
		"W": "not a number in cp_J_kgK: abc",
	}
	for k, v := range want {
		if cat.Bad[k] != v {
			t.Errorf("%s: %q, want %q", k, cat.Bad[k], v)
		}
	}
}

func TestParseCase(t *testing.T) {
	tests := []struct {
		name    string
		row     map[string]string
		wantErr string
		check   func(Case) bool
	}{
		{"defaults name", map[string]string{"material": " M ", "power_W": "1", "speed_mm_s": "2", "spot_um": "3", "absorptivity": "0.5"}, "",
			func(c Case) bool { return c.Name == "CASE" && c.Material == "M" && c.Hatch == nil && c.T0 == nil }},
		{"spaces around numbers", map[string]string{"case": "K", "power_W": " 1 ", "speed_mm_s": "2", "spot_um": "3", "absorptivity": "0.5", "hatch_um": " 7 "}, "",
			func(c Case) bool { return c.Power == 1 && *c.Hatch == 7 }},
		{"missing power", map[string]string{"speed_mm_s": "2", "spot_um": "3", "absorptivity": "0.5"}, "missing value: power_W", nil},
		{"bad number", map[string]string{"power_W": "abc", "speed_mm_s": "2", "spot_um": "3", "absorptivity": "0.5"}, "could not convert string to float: 'abc'", nil},
		{"hex is not a number", map[string]string{"power_W": "0x10", "speed_mm_s": "2", "spot_um": "3", "absorptivity": "0.5"}, "could not convert string to float: '0x10'", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, err := parseCase(tc.row)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("err %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || !tc.check(c) {
				t.Errorf("case %+v err %v", c, err)
			}
		})
	}
}
