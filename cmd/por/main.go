package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

const usage = `por - proof of reserves with a merkle sum tree

usage:
  por build    --in balances.csv --out tree/
  por verify   --proof alice.json --root root.json
  por reserves --liabilities root.json --reserves reserves.json
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	case "build":
		err = runBuild(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	case "reserves":
		err = runReserves(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "por:", err)
		os.Exit(1)
	}
}
