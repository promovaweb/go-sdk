// Command gosdk manages the Promovaweb Go SDK multi-module monorepo.
// It uses only the Go standard library and runs 100% offline.
package main

import (
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
