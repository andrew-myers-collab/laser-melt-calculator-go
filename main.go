// Command lasermelt is an education-only laser melting calculator.
// It gives no machine settings and no safety clearance.
//
// Exit codes: 0 = results and no error check, 1 = an error check fired
// (or a demo mismatch), 2 = usage or file error.
package main

import (
	"embed"
	"os"
)

// The demo and the default materials come from these embedded files,
// so the binary works from any folder.
//
//go:embed data/materials.csv samples/cases.csv samples/expected.json
var assets embed.FS

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
