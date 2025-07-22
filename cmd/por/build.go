package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/HelenArams/proof-of-reserves/sumtree"
)

func runBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	in := fs.String("in", "", "balances csv")
	out := fs.String("out", "tree", "output directory")
	seedHex := fs.String("seed", "", "hex seed for reproducible output (demo/testing only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" {
		return errors.New("build: --in is required")
	}

	var opts sumtree.Options
	if *seedHex != "" {
		b, err := hex.DecodeString(*seedHex)
		if err != nil || len(b) > 32 {
			return errors.New("build: --seed must be up to 32 bytes of hex")
		}
		var seed [32]byte
		copy(seed[:], b)
		opts.Seed = &seed
		fmt.Fprintln(os.Stderr, "warning: fixed seed, nonces are predictable - do not publish this tree")
	}

	f, err := os.Open(*in)
	if err != nil {
		return err
	}
	assets, accounts, err := readBalances(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", *in, err)
	}

	tree, err := sumtree.Build(assets, accounts, opts)
	if err != nil {
		return err
	}

	proofDir := filepath.Join(*out, "proofs")
	if err := os.MkdirAll(proofDir, 0o755); err != nil {
		return err
	}
	root := tree.Root()
	if err := writeJSON(filepath.Join(*out, "root.json"), root); err != nil {
		return err
	}
	for _, a := range accounts {
		p, err := tree.Proof(a.ID)
		if err != nil {
			return err
		}
		if err := writeJSON(filepath.Join(proofDir, a.ID+".json"), p); err != nil {
			return err
		}
	}

	fmt.Printf("users:     %d (%d leaves, depth %d)\n", len(accounts), root.LeafCount, tree.Depth())
	fmt.Printf("root:      %s\n", root.Hash)
	for i, a := range root.Assets {
		fmt.Printf("total %-5s %d\n", a, root.Totals[i])
	}
	fmt.Printf("wrote %s and %d proofs to %s\n", filepath.Join(*out, "root.json"), len(accounts), proofDir)
	return nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
