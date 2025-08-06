// Package sumtree implements a multi-asset Merkle sum tree for
// exchange-style proof of liabilities.
//
// Every node carries a hash and one running sum per asset. Leaves commit to
// a user (through a salted hash of the user ID) and to that user's balances;
// inner nodes commit to both children's hashes and both children's sums, so
// a sum can't be changed anywhere without changing the root hash.
package sumtree

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

// Domain separation prefixes. Without them a leaf could be reinterpreted as
// an inner node (or the other way round) if the byte lengths happen to line up.
const (
	prefixUser = 0x00
	prefixLeaf = 0x01
	prefixNode = 0x02
)

// NonceSize is the length of the per-user random salt.
const NonceSize = 32

// Hash is a SHA-256 digest.
type Hash [sha256.Size]byte

func (h Hash) String() string { return hex.EncodeToString(h[:]) }

func (h Hash) MarshalText() ([]byte, error) {
	return []byte(h.String()), nil
}

func (h *Hash) UnmarshalText(b []byte) error {
	if hex.DecodedLen(len(b)) != len(h) {
		return fmt.Errorf("hash: want %d hex chars, got %d", 2*len(h), len(b))
	}
	_, err := hex.Decode(h[:], b)
	return err
}

// UserCommitment hides the user ID behind a random nonce. The nonce is only
// given to the user, so a sibling hash in someone else's proof reveals nothing.
func UserCommitment(userID string, nonce [NonceSize]byte) Hash {
	h := sha256.New()
	h.Write([]byte{prefixUser})
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(userID)))
	h.Write(n[:])
	h.Write([]byte(userID))
	h.Write(nonce[:])
	var out Hash
	h.Sum(out[:0])
	return out
}

// hashBufSize covers a node with up to 6 assets without touching the heap.
const hashBufSize = 1 + 2*sha256.Size + 2*6*8

func leafHash(commit Hash, balances []uint64) Hash {
	var arr [hashBufSize]byte
	b := append(arr[:0], prefixLeaf)
	b = append(b, commit[:]...)
	b = appendSums(b, balances)
	return sha256.Sum256(b)
}

// nodeHash includes the children's sums separately rather than only their
// total. Hashing just the total is the classic bug in the original sum tree
// proposal: it lets a malicious prover shift value between siblings.
func nodeHash(left, right Hash, leftSums, rightSums []uint64) Hash {
	var arr [hashBufSize]byte
	b := append(arr[:0], prefixNode)
	b = append(b, left[:]...)
	b = append(b, right[:]...)
	b = appendSums(b, leftSums)
	b = appendSums(b, rightSums)
	return sha256.Sum256(b)
}

func appendSums(b []byte, sums []uint64) []byte {
	for _, s := range sums {
		b = binary.BigEndian.AppendUint64(b, s)
	}
	return b
}

// ErrOverflow is returned when a sum doesn't fit in uint64.
var ErrOverflow = errors.New("sumtree: balance sum overflows uint64")

// addSums returns a+b element-wise, failing on overflow.
func addSums(a, b []uint64) ([]uint64, error) {
	out := make([]uint64, len(a))
	if err := addSumsInto(out, a, b); err != nil {
		return nil, err
	}
	return out, nil
}

func addSumsInto(dst, a, b []uint64) error {
	if len(a) != len(b) {
		return fmt.Errorf("sumtree: asset count mismatch (%d vs %d)", len(a), len(b))
	}
	for i := range a {
		s := a[i] + b[i]
		if s < a[i] {
			return ErrOverflow
		}
		dst[i] = s
	}
	return nil
}
