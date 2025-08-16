package sumtree

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func cloneProof(p Proof) Proof {
	q := p
	q.Assets = slices.Clone(p.Assets)
	q.Balances = slices.Clone(p.Balances)
	q.Path = make([]Step, len(p.Path))
	for i, s := range p.Path {
		q.Path[i] = Step{Side: s.Side, Hash: s.Hash, Sums: slices.Clone(s.Sums)}
	}
	return q
}

func TestTamperedProofFails(t *testing.T) {
	tr, err := Build(testAssets, accounts(7), Options{})
	if err != nil {
		t.Fatal(err)
	}
	root := tr.Root()
	orig, _ := tr.Proof("d")

	tamper := map[string]func(*Proof){
		"wrong balance":      func(p *Proof) { p.Balances[0]++ },
		"balance moved":      func(p *Proof) { p.Balances[0]--; p.Path[0].Sums[0]++ },
		"sibling hash":       func(p *Proof) { p.Path[1].Hash[0] ^= 1 },
		"sibling sum":        func(p *Proof) { p.Path[2].Sums[1]-- },
		"swapped side":       func(p *Proof) { p.Path[0].Side = flip(p.Path[0].Side) },
		"other user id":      func(p *Proof) { p.UserID = "e" },
		"nonce":              func(p *Proof) { p.Nonce = "00" + p.Nonce[2:] },
		"truncated path":     func(p *Proof) { p.Path = p.Path[:len(p.Path)-1] },
		"extra step":         func(p *Proof) { p.Path = append(p.Path, Step{Side: "right", Sums: Amounts{0, 0}}) },
		"sibling sum zeroed": func(p *Proof) { p.Path[2].Sums = Amounts{0, 0} },
	}
	for name, f := range tamper {
		p := cloneProof(orig)
		f(&p)
		if err := Verify(p, root); err == nil {
			t.Errorf("%s: tampered proof verified", name)
		}
	}
	if err := Verify(orig, root); err != nil {
		t.Fatalf("original proof broken by tests: %v", err)
	}
}

func TestWrongRootFails(t *testing.T) {
	tr, _ := Build(testAssets, accounts(4), Options{})
	other, _ := Build(testAssets, accounts(4), Options{}) // fresh nonces
	p, _ := tr.Proof("a")
	if err := Verify(p, other.Root()); !errors.Is(err, ErrMismatch) {
		t.Fatalf("got %v", err)
	}
}

func TestVerifyOverflowingProof(t *testing.T) {
	tr, _ := Build(testAssets, accounts(2), Options{})
	p, _ := tr.Proof("a")
	p.Path[0].Sums[0] = math.MaxUint64
	if err := Verify(p, tr.Root()); !errors.Is(err, ErrOverflow) {
		t.Fatalf("want overflow, got %v", err)
	}
}

func flip(s string) string {
	if s == "left" {
		return "right"
	}
	return "left"
}

func TestTamperedRootTotalsFail(t *testing.T) {
	tr, _ := Build(testAssets, accounts(6), Options{})
	p, _ := tr.Proof("b")

	root := tr.Root()
	root.Totals[0] += 1_000_000 // claim more liabilities than the tree holds
	if err := Verify(p, root); !errors.Is(err, ErrMismatch) {
		t.Fatalf("inflated totals: got %v", err)
	}

	root = tr.Root()
	root.Totals[1]--
	if err := Verify(p, root); !errors.Is(err, ErrMismatch) {
		t.Fatalf("deflated totals: got %v", err)
	}

	root = tr.Root()
	root.LeafCount *= 2
	if err := Verify(p, root); err == nil {
		t.Fatal("wrong leaf count accepted")
	}
}
