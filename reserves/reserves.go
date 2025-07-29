// Package reserves compares the liabilities committed to in a sum tree root
// with a list of on-chain balances the exchange claims to control.
package reserves

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"sort"
	"strings"

	"github.com/HelenArams/proof-of-reserves/sumtree"
)

// Address is one wallet balance. Balance is a decimal string in the same
// minor unit as the liabilities file uses for that asset.
type Address struct {
	Asset   string `json:"asset"`
	Network string `json:"network,omitempty"`
	Address string `json:"address"`
	Balance string `json:"balance"`
}

// File is the reserves.json format.
type File struct {
	AsOf      string    `json:"as_of,omitempty"`
	Addresses []Address `json:"addresses"`
}

func Load(r io.Reader) (File, error) {
	var f File
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return File{}, err
	}
	return f, nil
}

// Totals sums balances per asset. big.Int because reserves aren't bounded
// by the tree's uint64 sums and a few cold wallets in wei add up fast.
func (f File) Totals() (map[string]*big.Int, error) {
	out := map[string]*big.Int{}
	seen := map[string]bool{}
	for i, a := range f.Addresses {
		asset := strings.ToUpper(strings.TrimSpace(a.Asset))
		if asset == "" || a.Address == "" {
			return nil, fmt.Errorf("address %d: asset and address are required", i)
		}
		key := asset + "/" + a.Address
		if seen[key] {
			// counting the same wallet twice is the cheapest way to fake reserves
			return nil, fmt.Errorf("address %s listed twice for %s", a.Address, asset)
		}
		seen[key] = true
		v, ok := new(big.Int).SetString(a.Balance, 10)
		if !ok || v.Sign() < 0 {
			return nil, fmt.Errorf("address %s: bad balance %q", a.Address, a.Balance)
		}
		if out[asset] == nil {
			out[asset] = new(big.Int)
		}
		out[asset].Add(out[asset], v)
	}
	return out, nil
}

// Row is the coverage result for one asset.
type Row struct {
	Asset       string
	Liabilities *big.Int
	Reserves    *big.Int
	// Ratio is reserves/liabilities, nil when there are no liabilities.
	Ratio *big.Rat
}

func (r Row) Covered() bool {
	return r.Reserves.Cmp(r.Liabilities) >= 0
}

// Coverage lines up liabilities from the root with reserve totals. Assets
// that only appear on one side are still reported.
func Coverage(root sumtree.Root, f File) ([]Row, error) {
	res, err := f.Totals()
	if err != nil {
		return nil, err
	}
	liab := map[string]*big.Int{}
	for i, a := range root.Assets {
		liab[a] = new(big.Int).SetUint64(root.Totals[i])
	}
	assets := map[string]bool{}
	for a := range liab {
		assets[a] = true
	}
	for a := range res {
		assets[a] = true
	}

	rows := make([]Row, 0, len(assets))
	for a := range assets {
		r := Row{Asset: a, Liabilities: orZero(liab[a]), Reserves: orZero(res[a])}
		if r.Liabilities.Sign() > 0 {
			r.Ratio = new(big.Rat).SetFrac(r.Reserves, r.Liabilities)
		}
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Asset < rows[j].Asset })
	return rows, nil
}

func orZero(v *big.Int) *big.Int {
	if v == nil {
		return new(big.Int)
	}
	return v
}
