package sumtree

import (
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
)

// Step is one sibling on the path from a leaf to the root.
type Step struct {
	// Side is where the sibling sits: "left" or "right".
	Side string  `json:"side"`
	Hash Hash    `json:"hash"`
	Sums Amounts `json:"sums"`
}

// Proof lets a single user check that their balances are included in the
// published root. It reveals the sibling hashes and subtree sums on the path,
// but never another user's ID or individual balance (except, for very small
// trees, what can be inferred from the sibling leaf's sums).
type Proof struct {
	UserID   string   `json:"user_id"`
	Nonce    string   `json:"nonce"`
	Assets   []string `json:"assets"`
	Balances Amounts  `json:"balances"`
	Path     []Step   `json:"path"`
}

var ErrUnknownUser = errors.New("sumtree: user not in tree")

// Proof returns the inclusion proof for userID.
func (t *Tree) Proof(userID string) (Proof, error) {
	i, ok := t.index[userID]
	if !ok {
		return Proof{}, ErrUnknownUser
	}
	li := t.leaves[i]
	p := Proof{
		UserID:   userID,
		Nonce:    hex.EncodeToString(li.nonce[:]),
		Assets:   append([]string(nil), t.assets...),
		Balances: append(Amounts(nil), t.levels[0][i].sums...),
	}
	for _, lvl := range t.levels[:len(t.levels)-1] {
		var s Step
		if i%2 == 0 {
			s.Side = "right"
			s.Hash, s.Sums = lvl[i+1].hash, append(Amounts(nil), lvl[i+1].sums...)
		} else {
			s.Side = "left"
			s.Hash, s.Sums = lvl[i-1].hash, append(Amounts(nil), lvl[i-1].sums...)
		}
		p.Path = append(p.Path, s)
		i /= 2
	}
	return p, nil
}

// ErrMismatch means the proof does not lead to the published root.
var ErrMismatch = errors.New("sumtree: proof does not match root")

// Verify recomputes the path from the user's leaf and checks it against root.
func Verify(p Proof, root Root) error {
	if !slices.Equal(p.Assets, root.Assets) {
		return fmt.Errorf("sumtree: asset list differs from root (%v vs %v)", p.Assets, root.Assets)
	}
	if len(p.Balances) != len(root.Assets) || len(root.Totals) != len(root.Assets) {
		return fmt.Errorf("sumtree: %d balances / %d totals for %d assets", len(p.Balances), len(root.Totals), len(root.Assets))
	}
	nb, err := hex.DecodeString(p.Nonce)
	if err != nil || len(nb) != NonceSize {
		return errors.New("sumtree: bad nonce")
	}
	var nonce [NonceSize]byte
	copy(nonce[:], nb)

	hash := leafHash(UserCommitment(p.UserID, nonce), p.Balances)
	sums := []uint64(p.Balances)
	for i, s := range p.Path {
		if len(s.Sums) != len(sums) {
			return fmt.Errorf("sumtree: step %d has %d sums", i, len(s.Sums))
		}
		next, err := addSums(sums, s.Sums)
		if err != nil {
			return fmt.Errorf("step %d: %w", i, err)
		}
		switch s.Side {
		case "left":
			hash = nodeHash(s.Hash, hash, s.Sums, sums)
		case "right":
			hash = nodeHash(hash, s.Hash, sums, s.Sums)
		default:
			return fmt.Errorf("sumtree: step %d has bad side %q", i, s.Side)
		}
		sums = next
	}
	if hash != root.Hash {
		return ErrMismatch
	}
	// The hash only commits to the sums of the root's two children; the
	// totals field in root.json is a separate claim and has to match too,
	// otherwise someone can publish a correct hash next to made-up totals.
	if !slices.Equal(sums, root.Totals) {
		return fmt.Errorf("%w: totals %v, path sums to %v", ErrMismatch, root.Totals, sums)
	}
	if root.LeafCount > 0 && 1<<len(p.Path) != root.LeafCount {
		return fmt.Errorf("sumtree: path length %d does not match %d leaves", len(p.Path), root.LeafCount)
	}
	return nil
}
