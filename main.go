package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, out, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: catalog-check CODE")
		return 2
	}
	if args[0] == "--help" {
		fmt.Fprintln(out, "usage: catalog-check CODE")
		fmt.Fprintln(out, "       catalog-check --batch")
		return 0
	}
	if args[0] == "--batch" {
		return runBatch(os.Stdin, out, errOut)
	}
	if !validCatalogCode(args[0]) {
		fmt.Fprintln(errOut, "invalid catalog code: expected AA-123")
		return 1
	}
	fmt.Fprintln(out, args[0])
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
