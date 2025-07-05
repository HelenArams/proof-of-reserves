package sumtree

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Amounts is a list of balances that marshals as decimal strings. wei values
// blow past 2^53 quickly and a JS verifier would silently round JSON numbers.
type Amounts []uint64

func (a Amounts) MarshalJSON() ([]byte, error) {
	s := make([]string, len(a))
	for i, v := range a {
		s[i] = strconv.FormatUint(v, 10)
	}
	return json.Marshal(s)
}

func (a *Amounts) UnmarshalJSON(b []byte) error {
	var s []string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	out := make(Amounts, len(s))
	for i, v := range s {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return fmt.Errorf("amount %d: %w", i, err)
		}
		out[i] = n
	}
	*a = out
	return nil
}
