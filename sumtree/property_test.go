package sumtree

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
)

// Random trees: totals must equal the plain sum, every proof must verify,
// and a random one-unit change anywhere in a proof must be caught.
func TestRandomTrees(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 11))
	iters := 200
	if testing.Short() {
		iters = 20
	}
	for it := 0; it < iters; it++ {
		nAssets := 1 + r.IntN(4)
		assets := make([]string, nAssets)
		for i := range assets {
			assets[i] = fmt.Sprintf("A%d", i)
		}
		n := 1 + r.IntN(300)
		accs := make([]Account, n)
		want := make([]uint64, nAssets)
		for i := range accs {
			accs[i] = Account{ID: fmt.Sprintf("u%d", i), Balances: make([]uint64, nAssets)}
			for j := range accs[i].Balances {
				// mostly small, sometimes zero, sometimes large
				var v uint64
				switch r.IntN(4) {
				case 0:
				case 1:
					v = r.Uint64N(1 << 50)
				default:
					v = r.Uint64N(1_000_000)
				}
				accs[i].Balances[j] = v
				want[j] += v
			}
		}
		var seed [32]byte
		binary.LittleEndian.PutUint64(seed[:], r.Uint64())
		tr, err := Build(assets, accs, Options{Seed: &seed})
		if err != nil {
			t.Fatalf("iter %d: %v", it, err)
		}
		root := tr.Root()
		for j := range want {
			if root.Totals[j] != want[j] {
				t.Fatalf("iter %d asset %d: total %d, want %d", it, j, root.Totals[j], want[j])
			}
		}
		for _, a := range accs {
			p, err := tr.Proof(a.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err := Verify(p, root); err != nil {
				t.Fatalf("iter %d user %s: %v", it, a.ID, err)
			}
		}

		p, _ := tr.Proof(accs[r.IntN(n)].ID)
		mutate(r, &p)
		if err := Verify(p, root); err == nil {
			t.Fatalf("iter %d: mutated proof verified", it)
		}
	}
}

func mutate(r *rand.Rand, p *Proof) {
	k := r.IntN(len(p.Path) + 1)
	if k == len(p.Path) {
		j := r.IntN(len(p.Balances))
		p.Balances[j]++
		return
	}
	s := &p.Path[k]
	if r.IntN(2) == 0 {
		s.Hash[r.IntN(len(s.Hash))] ^= 1 << r.IntN(8)
	} else {
		s.Sums[r.IntN(len(s.Sums))]++
	}
}
