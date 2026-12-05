package main

import "math"

// Unit conversions. The code works in SI units and converts only at print.
const (
	umToM     = 1e-6
	mToUm     = 1e6
	mmSToMS   = 1e-3
	wM2ToWCm2 = 1e-4
	wM2ToMWCm = 1e-10
	jMToJMm   = 1e-3
	jM2ToJMm2 = 1e-6
	jM3ToJMm3 = 1e-9
	defaultT0 = 25.0
)

// Rules 1 to 12. All inputs are SI.

func diffusivity(k, rho, cp float64) float64 { return k / (rho * cp) }      // rule 1
func interactionTime(d, v float64) float64   { return d / v }               // rule 2
func timeConstant(w, alpha float64) float64  { return w * w / (4 * alpha) } // rule 3
func diffusionLength(alpha, ti float64) float64 {
	return math.Sqrt(4 * alpha * ti) // rule 4
}
func peclet(v, w, alpha float64) float64   { return v * w / alpha }             // rule 5
func absorbedPower(a, p float64) float64   { return a * p }                     // rule 6
func peakIntensity(p, w float64) float64   { return 2 * p / (math.Pi * w * w) } // rule 7
func lineEnergy(p, v float64) float64      { return p / v }                     // rule 8
func trackFluence(p, v, d float64) float64 { return p / (v * d) }               // rule 8
func arealEnergy(p, v, h float64) float64  { return p / (v * h) }               // rule 9
func volumetricEnergy(p, v, h, t float64) float64 {
	return p / (v * h * t) // rule 10
}

// meanIntensity is the mean inside the 1/e^2 radius (rule 7).
func meanIntensity(p, w float64) float64 {
	return (1 - math.Exp(-2)) * p / (math.Pi * w * w)
}

// meltEnthalpy is the heat per volume to melt from t0 (rule 11).
func meltEnthalpy(rho, cp, tMelt, t0, latent float64) float64 {
	// The float64 conversion stops a fused multiply-add on some CPUs.
	return rho * (float64(cp*(tMelt-t0)) + latent)
}

// sensibleEnthalpy is h_s of rule 12.
func sensibleEnthalpy(rho, cp, tMelt, t0 float64) float64 {
	return rho * cp * (tMelt - t0)
}

// normalizedEnthalpy is NH of rule 12. It is printed only.
func normalizedEnthalpy(a, p, hs, alpha, v, w float64) float64 {
	return a * p / (hs * math.Sqrt(math.Pi*alpha*v*math.Pow(w, 3)))
}

// Result maps a quantity key to its value in print units.
// A key that is absent means "n/a".
type Result map[string]float64

// compute returns the results of one case in print units.
// The case holds user units (W, mm/s, um, C).
func compute(c Case, m Material) Result {
	p, a := c.Power, c.Absorptivity
	v := c.Speed * mmSToMS
	d := c.Spot * umToM
	w := d / 2
	t0 := c.t0()
	alpha := diffusivity(m.K, m.Density, m.Cp)
	ti := interactionTime(d, v)
	tau := timeConstant(w, alpha)
	i0 := peakIntensity(p, w)
	hm := meltEnthalpy(m.Density, m.Cp, m.TMelt, t0, m.Latent)
	hs := sensibleEnthalpy(m.Density, m.Cp, m.TMelt, t0)

	r := Result{
		"alpha_m2_s":    alpha,
		"t_i_s":         ti,
		"tau_s":         tau,
		"ti_over_tau":   ti / tau,
		"l_d_um":        diffusionLength(alpha, ti) * mToUm,
		"pe":            peclet(v, w, alpha),
		"p_abs_W":       absorbedPower(a, p),
		"i0_W_cm2":      i0 * wM2ToWCm2,
		"i0_MW_cm2":     i0 * wM2ToMWCm,
		"i_mean_W_cm2":  meanIntensity(p, w) * wM2ToWCm2,
		"e_line_J_mm":   lineEnergy(p, v) * jMToJMm,
		"e_track_J_mm2": trackFluence(p, v, d) * jM2ToJMm2,
		"h_m_J_mm3":     hm * jM3ToJMm3,
		"nh":            normalizedEnthalpy(a, p, hs, alpha, v, w),
	}
	if c.Hatch != nil {
		h := *c.Hatch * umToM
		r["e_areal_J_mm2"] = arealEnergy(p, v, h) * jM2ToJMm2
		if c.Layer != nil {
			ved := volumetricEnergy(p, v, h, *c.Layer*umToM)
			r["ved_J_mm3"] = ved * jM3ToJMm3
			r["r_m"] = a * ved / hm
		}
	}
	return r
}
