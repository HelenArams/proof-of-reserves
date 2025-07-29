package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/HelenArams/proof-of-reserves/sumtree"
)

func buildExample(t *testing.T) string {
	t.Helper()
	out := t.TempDir()
	if err := runBuild([]string{"--in", "../../examples/balances.csv", "--out", out, "--seed", "01"}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestBuildThenVerify(t *testing.T) {
	out := buildExample(t)
	for _, u := range []string{"alice", "carol", "judy"} {
		err := runVerify([]string{"--proof", filepath.Join(out, "proofs", u+".json"), "--root", filepath.Join(out, "root.json")})
		if err != nil {
			t.Errorf("%s: %v", u, err)
		}
	}
}

func TestVerifyRejectsEditedBalance(t *testing.T) {
	out := buildExample(t)
	path := filepath.Join(out, "proofs", "bob.json")
	var p sumtree.Proof
	if err := readJSON(path, &p); err != nil {
		t.Fatal(err)
	}
	p.Balances[2] += 1_000_000
	if err := writeJSON(path, p); err != nil {
		t.Fatal(err)
	}
	if err := runVerify([]string{"--proof", path, "--root", filepath.Join(out, "root.json")}); err == nil {
		t.Fatal("edited proof verified")
	}
}

func TestBuildIsReproducibleWithSeed(t *testing.T) {
	a, b := buildExample(t), buildExample(t)
	ra, _ := os.ReadFile(filepath.Join(a, "root.json"))
	rb, _ := os.ReadFile(filepath.Join(b, "root.json"))
	if string(ra) != string(rb) {
		t.Fatal("root.json differs between runs with the same seed")
	}
}

func TestReservesExample(t *testing.T) {
	out := buildExample(t)
	// the example data is deliberately short on USDT
	err := runReserves([]string{"--liabilities", filepath.Join(out, "root.json"), "--reserves", "../../examples/reserves.json"})
	if err == nil || err.Error() != "1 asset(s) not fully covered" {
		t.Fatalf("got %v", err)
	}
}
