package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/HelenArams/proof-of-reserves/sumtree"
)

func runVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	proofPath := fs.String("proof", "", "user proof json")
	rootPath := fs.String("root", "", "published root.json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *proofPath == "" || *rootPath == "" {
		return errors.New("verify: --proof and --root are required")
	}
	var p sumtree.Proof
	if err := readJSON(*proofPath, &p); err != nil {
		return err
	}
	var root sumtree.Root
	if err := readJSON(*rootPath, &root); err != nil {
		return err
	}
	if err := sumtree.Verify(p, root); err != nil {
		return fmt.Errorf("proof for %q is INVALID: %w", p.UserID, err)
	}
	fmt.Printf("OK: %s is included in root %s\n", p.UserID, root.Hash)
	for i, a := range p.Assets {
		fmt.Printf("  %-5s %s\n", a, fmtAmount(p.Balances[i]))
	}
	return nil
}

func fmtAmount(v uint64) string { return fmt.Sprintf("%d", v) }
