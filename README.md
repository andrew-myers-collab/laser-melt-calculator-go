> **WARNING:** This is a teaching calculator. It gives no laser settings and no safety clearance. Laser
> melting uses Class 4 lasers that cause eye and skin injury and fire. Use a laser only under your site's
> laser safety program and a qualified laser safety officer.

# laser-melt-calculator-go

[![ci](https://github.com/andrew-myers-collab/laser-melt-calculator-go/actions/workflows/ci.yml/badge.svg)](https://github.com/andrew-myers-collab/laser-melt-calculator-go/actions/workflows/ci.yml)

A Go port of `laser-melt-calculator` (Python). Same formulas, same check IDs, same rounding, same exit codes,
same results on the same synthetic data.

## Problem

Students and new process engineers often mix units and definitions when they compare laser melting cases, so
two "energy density" numbers do not mean the same thing. `lasermelt` takes material data and beam data and
prints the thermal diffusivity, thermal time constant, absorbed power, intensity, and energy densities with
one stated set of formulas. It is for education only. It gives no machine settings and no safety clearance.

## Quick start

Go 1.24 or later, standard library only.

```
go run . demo
go run . calc --material DEMO-STEEL-LIKE --power 200 --speed 800 --spot 80 --absorptivity 0.35 --hatch 100 --layer 30
go run . batch samples/cases.csv --format csv
go run . materials
go test ./...
```

Exit codes: 0 = results and no error check; 1 = an error check fired (or a demo mismatch); 2 = usage or file
error. `--spot` is the 1/e^2 beam diameter (D4sigma, ISO 11146-1:2021) in um. `--t0` defaults to 25 C.

Commands and options are the same as the original:

| Command | Options |
|---|---|
| `calc` | `--material` `--power` (W) `--speed` (mm/s) `--spot` (um) `--absorptivity` (all required), `--hatch` (um), `--layer` (um), `--t0` (C), `--materials FILE`, `--format text\|json` |
| `batch CASES.csv` | `--materials FILE`, `--format text\|csv\|json`, `--out FILE` |
| `materials` | `--materials FILE` (exit 1 when a row fails IN006) |
| `demo` | none |

## Formulas

Symbols: P power (W), v speed (m/s), d spot diameter (m), w = d/2, A absorptivity, h hatch (m), t layer (m),
rho density, cp specific heat, k conductivity, Tm melt temperature, T0 start temperature, Lf latent heat.
The code works in SI units and converts only at print.

| Rule | Quantity | Formula | Print unit |
|---|---|---|---|
| 1 | Thermal diffusivity | alpha = k / (rho cp) | m^2/s |
| 2 | Interaction time | t_i = d / v | s |
| 3 | Thermal time constant | tau = w^2 / (4 alpha); t_i / tau is also printed | s |
| 4 | Diffusion length | l_d = sqrt(4 alpha t_i) | um |
| 5 | Peclet number | Pe = v w / alpha | - |
| 6 | Absorbed power | P_abs = A P | W |
| 7 | Peak intensity (Gaussian) | I0 = 2 P / (pi w^2) | W/cm^2, MW/cm^2 |
| 7 | Mean intensity inside the 1/e^2 radius | I_mean = (1 - e^-2) P / (pi w^2) | W/cm^2 |
| 8 | Line energy; track fluence | E_L = P / v; E_track = P / (v d) | J/mm; J/mm^2 |
| 9 | Areal energy density (needs hatch) | E_A = P / (v h) | J/mm^2 |
| 10 | Volumetric energy density (needs hatch and layer) | VED = P / (v h t) | J/mm^3 |
| 11 | Melt enthalpy per volume; melt energy ratio | H_m = rho (cp (Tm - T0) + Lf); R_m = A VED / H_m | J/mm^3; - |
| 12 | Normalized enthalpy | NH = A P / (h_s sqrt(pi alpha v w^3)), h_s = rho cp (Tm - T0) | - |

Conventions (the same as the original):
- Pe uses v w / alpha. Other authors use v w / (2 alpha). Compare only within one convention.
- I0 and I_mean use the incident power P, not the absorbed power.
- NH has the form of King et al. (ref. 4), originally from Hann et al. (ref. 5). The tool prints the value
  only and draws no conclusion from it.
- VED and R_m use the incident power in the VED, then multiply by A in R_m.

VED folds four inputs into one number. Different input sets with the same VED can give different melt
behavior (Bertoli et al., ref. 3). Use VED as a bookkeeping label for a case, not as a design target.

## Checks

| ID | Level | Meaning |
|---|---|---|
| IN001 | error | Material not in the materials file |
| IN002 | error | P, v, or d <= 0 |
| IN003 | error | A outside (0, 1] |
| IN004 | error | Tm <= T0 |
| IN005 | error | Hatch or layer <= 0 when given |
| IN006 | error | Material row has a value <= 0 or a missing column (`materials` reports it too) |
| IN007 | warning | Only one of hatch and layer given (VED is n/a) |
| IN008 | warning | A > 0.95 or A < 0.02 (outside the usual range for metals; check the source) |
| IN009 | warning | d < 10 um or d > 2000 um, or v > 10000 mm/s |
| IN010 | info | T0 >= 0.5 Tm in Celsius (preheat case; constant properties are less valid) |

An error check gives no results for that case and exit code 1. Warnings and info lines do not change the exit
code. Every output format ends with: `Education only. Not machine settings. Not a safety clearance.`
(JSON key `notice`).

## Sample output

`go run . demo` (the same text as the demo of the original):

```
CASE C01  DEMO-STEEL-LIKE  P 200.0 W  v 800.0 mm/s  d 80.0 um  A 0.35
thermal_diffusivity            5.063e-06  m^2/s
interaction_time               0.0001000  s
thermal_time_constant          7.900e-05  s
t_i/tau                            1.266  -
diffusion_length                   45.00  um
peclet_number                      6.320  -
absorbed_power                     70.00  W
peak_intensity                 7.958e+06  W/cm^2
peak_intensity                     7.958  MW/cm^2
mean_intensity                 3.440e+06  W/cm^2
line_energy                       0.2500  J/mm
track_fluence                      3.125  J/mm^2
areal_energy_density               2.500  J/mm^2
volumetric_energy_density          83.33  J/mm^3
melt_enthalpy                      7.683  J/mm^3
melt_energy_ratio                  3.796  -
normalized_enthalpy                13.98  -

C01  DEMO-STEEL-LIKE  VED 83.33 J/mm^3  NH 13.98  expected OK
C02  DEMO-STEEL-LIKE  VED 41.67 J/mm^3  NH 9.883  expected OK
C03  DEMO-AL-LIKE  VED 62.50 J/mm^3  NH 3.949  expected OK
C04  DEMO-AL-LIKE  VED 31.25 J/mm^3  NH 2.792  expected OK
C05  DEMO-TI-LIKE  VED 79.37 J/mm^3  NH 29.22  expected OK
C06  DEMO-TI-LIKE  VED n/a J/mm^3  NH 20.66  expected OK
6 case(s): 6 OK, 0 mismatch

Education only. Not machine settings. Not a safety clearance.
```

## Design notes

- One `main` package, one file per concern: `physics.go` (rules 1 to 12), `checks.go` (IN001 to IN010),
  `input.go` (CSV reading and materials), `report.go` (text, CSV, JSON), `cli.go` (commands), `pyfmt.go`
  (number text).
- A result is a `map[string]float64`. A key that is absent means "n/a" (null in JSON). A fixed list of
  quantities sets the row order, the JSON key order, and the CSV column order.
- Optional inputs (hatch, layer, T0) are `*float64`; nil means "not given".
- `pyfmt.go` gives the same number text as the original: 4 significant figures with trailing zeros for the
  text report, the shortest round-trip form for CSV and JSON, and `%g` for the header and materials list.
- The JSON writer is hand written so that the key order and the two-space layout match the original.
- The demo data, the expected values, and the default materials file are embedded with `embed`, so the
  binary runs from any folder.
- The materials data has three made-up materials with round values, each marked "illustrative, not for
  design". Pass your own file with `--materials`. The tool does not check that a value is physically right.
- Constant properties and a Gaussian beam are assumed, as in the original.

## Golden files and tests

`golden/` holds 15 cases made by the original on synthetic inputs (see `golden/README.md`): clean, planted
defects, and edge cases, in text, CSV, and JSON, plus `calc`, `materials`, and `demo`. The tests compare the
output of the port with each file. Text must be equal character for character. In CSV and JSON, numbers must
agree to a relative 1e-12 (the last binary digit of `pow` and `exp` can differ between runtimes).

The tests are table-driven: formulas, each check ID (fires and does not fire), number formats, input errors
and exit codes, the demo, and the README warning.

## Differences from the original

- Language and entry point: Go, `go run . <command>` instead of `python -m lasermelt <command>`.
- Usage errors: the exit code (2) and the error text after `error:` are the same, but the usage line and the
  help text are shorter than the argparse text. Abbreviated option names (for example `--pow`) are not
  accepted.
- Number input: hexadecimal numbers and numbers with `_` separators are rejected. NaN and infinity input
  print as `nan` and `inf` as in the original, but this path is not covered by a golden file.
- The `tools/gen_samples.py` script of the original is not ported. The sample files are copies.
- The original has no HTML or SVG output, so nothing of that kind is left out. All rules (IN001 to IN010,
  formulas 1 to 12) are ported.

## Limits

No inverse solve, no recommended parameters, no process windows, no melt pool size, no keyhole, porosity, or
quality verdicts, no temperature-dependent properties, no pulsed lasers, no laser safety calculation (MPE,
NOHD, class, eyewear OD), no machine connection, no plots. A result from this tool says nothing about whether
a real part or a real laser setup is acceptable. A person has not yet checked the formulas against the cited
papers (the same status as the original).

## References

1. ISO 11146-1:2021, Lasers and laser-related equipment, test methods for laser beam widths, divergence
   angles and beam propagation ratios, Part 1 (edition 2).
2. IEC 60825-1:2014 (edition 3.0) and ANSI Z136.1-2022. Cited only for the WARNING (Class 4 hazard).
   The tool makes no classification or safety claim.
3. U. Scipioni Bertoli et al., Materials & Design 113 (2017) 331-340.
4. W. E. King et al., J. Mater. Process. Technol. 214(12) (2014).
5. D. B. Hann, J. Iammi, J. Folkes, J. Phys. D 44 (2011) 445401.

## Data and license

All data is synthetic. License: MIT, see `LICENSE`.
