package sumtree

import (
	"errors"
	"math"
	"testing"
)

var testAssets = []string{"BTC", "ETH"}

func accounts(n int) []Account {
	out := make([]Account, n)
	for i := range out {
		out[i] = Account{ID: string(rune('a' + i)), Balances: []uint64{uint64(i + 1), uint64(10 * (i + 1))}}
	}
	return out
}

func TestTotals(t *testing.T) {
	for n := 1; n <= 9; n++ {
		tr, err := Build(testAssets, accounts(n), Options{})
		if err != nil {
			t.Fatal(err)
		}
		r := tr.Root()
		want := uint64(n * (n + 1) / 2)
		if r.Totals[0] != want || r.Totals[1] != 10*want {
			t.Errorf("n=%d: totals %v, want [%d %d]", n, r.Totals, want, 10*want)
		}
	}
}

func TestOddLeaves(t *testing.T) {
	for _, n := range []int{1, 3, 5, 7, 9, 33} {
		tr, err := Build(testAssets, accounts(n), Options{})
		if err != nil {
			t.Fatal(err)
		}
		leaves := tr.levels[0]
		if len(leaves)&(len(leaves)-1) != 0 || len(leaves) < n {
			t.Fatalf("n=%d: %d leaves, want power of two >= n", n, len(leaves))
		}
		pads := 0
		for i, li := range tr.leaves {
			if li.userID == "" {
				pads++
				for _, s := range leaves[i].sums {
					if s != 0 {
						t.Fatalf("padding leaf %d has non-zero sum", i)
					}
				}
			}
		}
		if pads != len(leaves)-n {
			t.Fatalf("n=%d: %d padding leaves, want %d", n, pads, len(leaves)-n)
		}
	}
}

func TestPadSize(t *testing.T) {
	cases := map[int]int{1: 2, 2: 2, 3: 4, 4: 4, 5: 8, 1000: 1024, 1 << 20: 1 << 20}
	for in, want := range cases {
		if got := padSize(in); got != want {
			t.Errorf("padSize(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestDeterministicWithSeed(t *testing.T) {
	seed := [32]byte{1, 2, 3}
	a, err := Build(testAssets, accounts(11), Options{Seed: &seed})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Build(testAssets, accounts(11), Options{Seed: &seed})
	if a.Root().Hash != b.Root().Hash {
		t.Fatal("same seed, different roots")
	}
	pa, _ := a.Proof("c")
	pb, _ := b.Proof("c")
	if pa.Nonce != pb.Nonce {
		t.Fatal("same seed, different nonces")
	}

	other := [32]byte{9}
	c, _ := Build(testAssets, accounts(11), Options{Seed: &other})
	if a.Root().Hash == c.Root().Hash {
		t.Fatal("different seeds, same root")
	}
	if a.Root().Totals[0] != c.Root().Totals[0] {
		t.Fatal("totals depend on seed")
	}
}

func TestShuffled(t *testing.T) {
	seed := [32]byte{42}
	tr, _ := Build(testAssets, accounts(16), Options{Seed: &seed})
	inOrder := true
	for i, li := range tr.leaves {
		if li.userID != string(rune('a'+i)) {
			inOrder = false
		}
	}
	if inOrder {
		t.Fatal("leaves kept input order")
	}
}

func TestSumOverflow(t *testing.T) {
	accs := []Account{
		{ID: "whale", Balances: []uint64{math.MaxUint64, 0}},
		{ID: "shrimp", Balances: []uint64{1, 0}},
	}
	if _, err := Build(testAssets, accs, Options{}); !errors.Is(err, ErrOverflow) {
		t.Fatalf("want ErrOverflow, got %v", err)
	}
}

func TestBuildRejects(t *testing.T) {
	cases := map[string][]Account{
		"dup":        {{ID: "a", Balances: []uint64{1, 1}}, {ID: "a", Balances: []uint64{1, 1}}},
		"empty id":   {{ID: "", Balances: []uint64{1, 1}}},
		"bad length": {{ID: "a", Balances: []uint64{1}}},
	}
	for name, accs := range cases {
		if _, err := Build(testAssets, accs, Options{}); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := Build(testAssets, nil, Options{}); err == nil {
		t.Error("empty input accepted")
	}
}
