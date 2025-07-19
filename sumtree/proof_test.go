package sumtree

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestProofsVerify(t *testing.T) {
	for n := 1; n <= 9; n++ {
		accs := accounts(n)
		tr, err := Build(testAssets, accs, Options{})
		if err != nil {
			t.Fatal(err)
		}
		root := tr.Root()
		for _, a := range accs {
			p, err := tr.Proof(a.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err := Verify(p, root); err != nil {
				t.Errorf("n=%d user=%s: %v", n, a.ID, err)
			}
		}
	}
}

func TestProofJSONRoundTrip(t *testing.T) {
	tr, _ := Build(testAssets, accounts(4), Options{})
	p, _ := tr.Proof("c")
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var back Proof
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if err := Verify(back, tr.Root()); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownUser(t *testing.T) {
	tr, _ := Build(testAssets, accounts(2), Options{})
	if _, err := tr.Proof("nobody"); !errors.Is(err, ErrUnknownUser) {
		t.Fatalf("got %v", err)
	}
}
