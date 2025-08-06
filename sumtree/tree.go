package sumtree

import (
	crand "crypto/rand"
	"errors"
	"fmt"
	"math/bits"
	"math/rand/v2"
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

// Options controls tree construction.
type Options struct {
	// Seed makes nonces, shuffling and padding reproducible. Leave nil in
	// production: a known seed lets anyone brute-force user IDs out of the
	// leaf commitments.
	Seed *[32]byte
}

// Build creates a tree over the given accounts. Leaves are shuffled so the
// position in the tree says nothing about the input order (e.g. signup date),
// and the leaf count is padded to a power of two with zero-balance leaves so
// the tree depth only leaks a rough upper bound of the user count.
func Build(assets []string, accounts []Account, opts Options) (*Tree, error) {
	if len(assets) == 0 {
		return nil, errors.New("sumtree: no assets")
	}
	if len(accounts) == 0 {
		return nil, errors.New("sumtree: no accounts")
	}
	var seed [32]byte
	if opts.Seed != nil {
		seed = *opts.Seed
	} else if _, err := crand.Read(seed[:]); err != nil {
		return nil, err
	}
	// ChaCha8 seeded from crypto/rand is a CSPRNG, so it's fine for nonces.
	src := rand.NewChaCha8(seed)
	rng := rand.New(src)

	seen := make(map[string]struct{}, len(accounts))
	for i, a := range accounts {
		if a.ID == "" {
			return nil, fmt.Errorf("sumtree: account %d has empty id", i)
		}
		if len(a.Balances) != len(assets) {
			return nil, fmt.Errorf("sumtree: account %q has %d balances, want %d", a.ID, len(a.Balances), len(assets))
		}
		if _, dup := seen[a.ID]; dup {
			return nil, fmt.Errorf("sumtree: duplicate account id %q", a.ID)
		}
		seen[a.ID] = struct{}{}
	}

	n := padSize(len(accounts))
	order := make([]int, n) // order[pos] = account index, or -1 for padding
	for i := range order {
		if i < len(accounts) {
			order[i] = i
		} else {
			order[i] = -1
		}
	}
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	t := &Tree{
		assets: append([]string(nil), assets...),
		leaves: make([]leafInfo, n),
		index:  make(map[string]int, len(accounts)),
	}
	leaves := make([]node, n)
	k := len(assets)
	flat := make([]uint64, n*k)
	for pos, ai := range order {
		li := &t.leaves[pos]
		src.Read(li.nonce[:])
		sums := flat[pos*k : (pos+1)*k : (pos+1)*k]
		if ai >= 0 {
			li.userID = accounts[ai].ID
			copy(sums, accounts[ai].Balances)
			t.index[li.userID] = pos
		}
		// padding leaves get a random commitment too, so they look like
		// ordinary zero-balance users from the outside
		leaves[pos] = node{hash: leafHash(UserCommitment(li.userID, li.nonce), sums), sums: sums}
	}
	if err := t.build(leaves); err != nil {
		return nil, err
	}
	return t, nil
}

// padSize returns the smallest power of two >= n, and at least 2 so a
// single-user tree still has a sibling.
func padSize(n int) int {
	if n <= 2 {
		return 2
	}
	return 1 << bits.Len(uint(n-1))
}

func (t *Tree) build(level []node) error {
	t.levels = [][]node{level}
	for len(level) > 1 {
		next := make([]node, len(level)/2)
		// one backing array per level instead of a small slice per node
		k := len(t.assets)
		flat := make([]uint64, len(next)*k)
		for i := range next {
			l, r := level[2*i], level[2*i+1]
			sums := flat[i*k : (i+1)*k : (i+1)*k]
			if err := addSumsInto(sums, l.sums, r.sums); err != nil {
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
