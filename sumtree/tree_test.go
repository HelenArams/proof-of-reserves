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
		tr, err := Build(testAssets, accounts(n))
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
	tr, err := Build(testAssets, accounts(5))
	if err != nil {
		t.Fatal(err)
	}
	for i, lvl := range tr.levels[:tr.Depth()] {
		if len(lvl)%2 != 0 {
			t.Fatalf("level %d has odd length %d", i, len(lvl))
		}
	}
	if tr.Depth() != 3 {
		t.Fatalf("depth %d, want 3", tr.Depth())
	}
}

func TestSumOverflow(t *testing.T) {
	accs := []Account{
		{ID: "whale", Balances: []uint64{math.MaxUint64, 0}},
		{ID: "shrimp", Balances: []uint64{1, 0}},
	}
	if _, err := Build(testAssets, accs); !errors.Is(err, ErrOverflow) {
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
		if _, err := Build(testAssets, accs); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := Build(testAssets, nil); err == nil {
		t.Error("empty input accepted")
	}
}
