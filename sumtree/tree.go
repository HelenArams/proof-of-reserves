package sumtree

import (
	"crypto/rand"
	"errors"
	"fmt"
)

// Account is one customer's liabilities. Balances are in the smallest unit
// of each asset (satoshi, wei, cents) and follow the order of the tree's
// asset list.
type Account struct {
	ID       string
	Balances []uint64
}

type node struct {
	hash Hash
	sums []uint64
}

type leafInfo struct {
	userID string
	nonce  [NonceSize]byte
}

// Tree is a built Merkle sum tree. levels[0] are the leaves, the last level
// holds the root.
type Tree struct {
	assets []string
	levels [][]node
	leaves []leafInfo // parallel to levels[0]; empty userID for padding
	index  map[string]int
}

// Build creates a tree over the given accounts.
func Build(assets []string, accounts []Account) (*Tree, error) {
	if len(assets) == 0 {
		return nil, errors.New("sumtree: no assets")
	}
	if len(accounts) == 0 {
		return nil, errors.New("sumtree: no accounts")
	}
	t := &Tree{
		assets: append([]string(nil), assets...),
		index:  make(map[string]int, len(accounts)),
	}
	leaves := make([]node, 0, len(accounts))
	for i, a := range accounts {
		if a.ID == "" {
			return nil, fmt.Errorf("sumtree: account %d has empty id", i)
		}
		if len(a.Balances) != len(assets) {
			return nil, fmt.Errorf("sumtree: account %q has %d balances, want %d", a.ID, len(a.Balances), len(assets))
		}
		if _, dup := t.index[a.ID]; dup {
			return nil, fmt.Errorf("sumtree: duplicate account id %q", a.ID)
		}
		var li leafInfo
		li.userID = a.ID
		if _, err := rand.Read(li.nonce[:]); err != nil {
			return nil, err
		}
		sums := append([]uint64(nil), a.Balances...)
		t.index[a.ID] = len(leaves)
		t.leaves = append(t.leaves, li)
		leaves = append(leaves, node{hash: leafHash(UserCommitment(a.ID, li.nonce), sums), sums: sums})
	}
	if err := t.build(leaves); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Tree) build(level []node) error {
	t.levels = [][]node{level}
	for len(level) > 1 {
		if len(level)%2 == 1 {
			// odd level: pair the last node with an empty zero-sum node
			level = append(level, node{sums: make([]uint64, len(t.assets))})
			t.levels[len(t.levels)-1] = level
		}
		next := make([]node, len(level)/2)
		for i := range next {
			l, r := level[2*i], level[2*i+1]
			sums, err := addSums(l.sums, r.sums)
			if err != nil {
				return err
			}
			next[i] = node{hash: nodeHash(l.hash, r.hash, l.sums, r.sums), sums: sums}
		}
		t.levels = append(t.levels, next)
		level = next
	}
	return nil
}

// Root is the public commitment the exchange publishes.
type Root struct {
	Hash      Hash     `json:"root_hash"`
	Assets    []string `json:"assets"`
	Totals    Amounts  `json:"totals"`
	LeafCount int      `json:"leaf_count"`
}

func (t *Tree) Root() Root {
	r := t.levels[len(t.levels)-1][0]
	return Root{
		Hash:      r.hash,
		Assets:    append([]string(nil), t.assets...),
		Totals:    append([]uint64(nil), r.sums...),
		LeafCount: len(t.levels[0]),
	}
}

// Depth is the number of levels above the leaves.
func (t *Tree) Depth() int { return len(t.levels) - 1 }
