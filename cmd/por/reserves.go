package main

import (
	"errors"
	"flag"
	"fmt"
	"math/big"
	"os"
	"text/tabwriter"

	"github.com/HelenArams/proof-of-reserves/reserves"
	"github.com/HelenArams/proof-of-reserves/sumtree"
)

func runReserves(args []string) error {
	fs := flag.NewFlagSet("reserves", flag.ContinueOnError)
	liabPath := fs.String("liabilities", "", "root.json from por build")
	resPath := fs.String("reserves", "", "reserves.json with wallet balances")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *liabPath == "" || *resPath == "" {
		return errors.New("reserves: --liabilities and --reserves are required")
	}
	var root sumtree.Root
	if err := readJSON(*liabPath, &root); err != nil {
		return err
	}
	if len(root.Totals) != len(root.Assets) {
		return fmt.Errorf("%s: %d totals for %d assets", *liabPath, len(root.Totals), len(root.Assets))
	}
	f, err := os.Open(*resPath)
	if err != nil {
		return err
	}
	file, err := reserves.Load(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", *resPath, err)
	}
	rows, err := reserves.Coverage(root, file)
	if err != nil {
		return err
	}

	fmt.Printf("root %s", root.Hash)
	if file.AsOf != "" {
		fmt.Printf(", reserves as of %s", file.AsOf)
	}
	fmt.Println()
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "asset\tliabilities\treserves\tcoverage\t\t")
	short := 0
	for _, r := range rows {
		ratio, status := "n/a", "ok"
		if r.Ratio != nil {
			pct := new(big.Rat).Mul(r.Ratio, big.NewRat(100, 1))
			ratio = pct.FloatString(2) + "%"
		}
		if !r.Covered() {
			status = "SHORT"
			short++
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t\n", r.Asset, r.Liabilities, r.Reserves, ratio, status)
	}
	tw.Flush()
	if short > 0 {
		return fmt.Errorf("%d asset(s) not fully covered", short)
	}
	return nil
}
