package sumtree

import (
	"fmt"
	"testing"
)

func benchAccounts(n, assets int) []Account {
	accs := make([]Account, n)
	for i := range accs {
		b := make([]uint64, assets)
		for j := range b {
			b[j] = uint64(i*7+j) % 100_000_000
		}
		accs[i] = Account{ID: fmt.Sprintf("user-%07d", i), Balances: b}
	}
	return accs
}

func benchmarkBuild(b *testing.B, n int) {
	assets := []string{"BTC", "ETH", "USDT"}
	accs := benchAccounts(n, len(assets))
	seed := [32]byte{1}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Build(assets, accs, Options{Seed: &seed}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBuild10k(b *testing.B) { benchmarkBuild(b, 10_000) }
func BenchmarkBuild1M(b *testing.B)  { benchmarkBuild(b, 1_000_000) }

func BenchmarkProof(b *testing.B) {
	accs := benchAccounts(100_000, 3)
	tr, err := Build([]string{"BTC", "ETH", "USDT"}, accs, Options{})
	if err != nil {
		b.Fatal(err)
	}
	root := tr.Root()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p, _ := tr.Proof(accs[i%len(accs)].ID)
		if err := Verify(p, root); err != nil {
			b.Fatal(err)
		}
	}
}
