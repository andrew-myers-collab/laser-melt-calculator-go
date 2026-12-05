# Golden files

Each folder is one case made by running the original Python tool `laser-melt-calculator` on synthetic
inputs. The expected values were not typed by hand.

- `cmd.txt`: the command line (after the program name). Paths are relative to the case folder.
- `expected.out`: the standard output of the original.
- `exit.txt`: the exit code of the original.
- `*.csv`: the input files of the case.

Cases: `clean-*` (samples/cases.csv, no check fires), `defects-*` (samples/defects.csv, one planted defect
per row), `edge-*` (samples/edge.csv with samples/edge-materials.csv: preheat, limits of A, d, and v,
invalid material rows, a blank T0, several checks in one row, and values with many digits), `calc-*`,
`materials-*`, and `demo`.

All data is synthetic.
