package main

import (
	"errors"
	"strings"
	"testing"
)

func TestReadBalances(t *testing.T) {
	in := `user_id,btc,ETH
# comment
alice,150000000,2000000000000000000
bob, 5,
`
	assets, accs, err := readBalances(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(assets, ",") != "BTC,ETH" {
		t.Fatalf("assets %v", assets)
	}
	if len(accs) != 2 || accs[0].Balances[1] != 2000000000000000000 || accs[1].Balances[0] != 5 || accs[1].Balances[1] != 0 {
		t.Fatalf("accounts %+v", accs)
	}
}

func TestReadBalancesRejects(t *testing.T) {
	cases := map[string]string{
		"negative":   "user_id,BTC\nalice,-1\n",
		"decimal":    "user_id,BTC\nalice,1.5\n",
		"overflow":   "user_id,BTC\nalice,18446744073709551616\n",
		"bad header": "id,BTC\nalice,1\n",
		"dup asset":  "user_id,BTC,btc\nalice,1,1\n",
		"path id":    "user_id,BTC\n../etc,1\n",
		"short row":  "user_id,BTC,ETH\nalice,1\n",
		"empty":      "",
	}
	for name, in := range cases {
		if _, _, err := readBalances(strings.NewReader(in)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	_, _, err := readBalances(strings.NewReader("user_id,BTC\nalice,-3\n"))
	if !errors.Is(err, errNegative) {
		t.Errorf("negative: got %v", err)
	}
}
