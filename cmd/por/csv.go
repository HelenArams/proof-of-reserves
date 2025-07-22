package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/HelenArams/proof-of-reserves/sumtree"
)

// user ids end up as file names, keep them boring
var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@-]*$`)

// readBalances parses
//
//	user_id,BTC,ETH
//	alice,150000000,0
//
// Amounts are integers in the asset's smallest unit. Empty cells count as 0.
func readBalances(r io.Reader) ([]string, []sumtree.Account, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.Comment = '#'
	header, err := cr.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, nil, errors.New("empty csv")
		}
		return nil, nil, err
	}
	if len(header) < 2 || strings.TrimSpace(header[0]) != "user_id" {
		return nil, nil, errors.New(`header must be "user_id,<asset>,<asset>..."`)
	}
	assets := make([]string, len(header)-1)
	seen := map[string]bool{}
	for i, h := range header[1:] {
		a := strings.ToUpper(strings.TrimSpace(h))
		if a == "" || seen[a] {
			return nil, nil, fmt.Errorf("bad or duplicate asset column %q", h)
		}
		seen[a] = true
		assets[i] = a
	}

	var accounts []sumtree.Account
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		line, _ := cr.FieldPos(0)
		id := strings.TrimSpace(rec[0])
		if !idPattern.MatchString(id) {
			return nil, nil, fmt.Errorf("line %d: invalid user id %q", line, id)
		}
		acc := sumtree.Account{ID: id, Balances: make([]uint64, len(assets))}
		for i, cell := range rec[1:] {
			v, err := parseAmount(cell)
			if err != nil {
				return nil, nil, fmt.Errorf("line %d, %s: %w", line, assets[i], err)
			}
			acc.Balances[i] = v
		}
		accounts = append(accounts, acc)
	}
	return assets, accounts, nil
}

var errNegative = errors.New("negative balance")

func parseAmount(s string) (uint64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if strings.HasPrefix(s, "-") {
		// a negative balance would let the exchange cancel out real
		// liabilities, so it is never allowed into the tree
		return 0, errNegative
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		var ne *strconv.NumError
		if errors.As(err, &ne) && errors.Is(ne.Err, strconv.ErrRange) {
			return 0, fmt.Errorf("%q does not fit in uint64", s)
		}
		return 0, fmt.Errorf("%q is not an integer amount in minor units", s)
	}
	return v, nil
}
