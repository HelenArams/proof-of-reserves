package sumtree

import (
	"errors"
	"math"
	"testing"
)

func TestDomainSeparation(t *testing.T) {
	var a, b Hash
	a[0], b[0] = 1, 2
	sums := []uint64{5}
	if leafHash(a, sums) == nodeHash(a, b, nil, sums) {
		t.Fatal("leaf and node hash collide")
	}
}

func TestUserCommitmentDependsOnNonce(t *testing.T) {
	var n1, n2 [NonceSize]byte
	n2[0] = 1
	if UserCommitment("alice", n1) == UserCommitment("alice", n2) {
		t.Fatal("nonce not mixed in")
	}
	// length prefix: ("ab", nonce) must not equal ("a", "b"+nonce...)
	if UserCommitment("ab", n1) == UserCommitment("a", n1) {
		t.Fatal("unexpected collision")
	}
}

func TestAddSumsOverflow(t *testing.T) {
	_, err := addSums([]uint64{math.MaxUint64, 1}, []uint64{1, 1})
	if !errors.Is(err, ErrOverflow) {
		t.Fatalf("want ErrOverflow, got %v", err)
	}
	got, err := addSums([]uint64{math.MaxUint64 - 1, 1}, []uint64{1, 2})
	if err != nil || got[0] != math.MaxUint64 || got[1] != 3 {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestHashTextRoundTrip(t *testing.T) {
	h := leafHash(Hash{}, []uint64{1, 2, 3})
	b, _ := h.MarshalText()
	var back Hash
	if err := back.UnmarshalText(b); err != nil || back != h {
		t.Fatalf("round trip: %v", err)
	}
	if err := back.UnmarshalText([]byte("abc")); err == nil {
		t.Fatal("short hex accepted")
	}
}
