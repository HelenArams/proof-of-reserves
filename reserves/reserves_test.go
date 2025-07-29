package reserves

import (
	"strings"
	"testing"

	"github.com/HelenArams/proof-of-reserves/sumtree"
)

func load(t *testing.T, s string) File {
	t.Helper()
	f, err := Load(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestCoverage(t *testing.T) {
	root := sumtree.Root{Assets: []string{"BTC", "ETH", "USDT"}, Totals: sumtree.Amounts{200, 1000, 0}}
	f := load(t, `{"addresses":[
		{"asset":"BTC","address":"a1","balance":"150"},
		{"asset":"btc","address":"a2","balance":"100"},
		{"asset":"ETH","address":"e1","balance":"990"},
		{"asset":"SOL","address":"s1","balance":"5"}
	]}`)
	rows, err := Coverage(root, f)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Row{}
	for _, r := range rows {
		got[r.Asset] = r
	}
	if len(rows) != 4 {
		t.Fatalf("rows %v", rows)
	}
	if r := got["BTC"]; r.Ratio.FloatString(2) != "1.25" || !r.Covered() {
		t.Errorf("BTC %v", r.Ratio)
	}
	if r := got["ETH"]; r.Ratio.FloatString(2) != "0.99" || r.Covered() {
		t.Errorf("ETH %v", r.Ratio)
	}
	if r := got["USDT"]; r.Ratio != nil || !r.Covered() {
		t.Errorf("USDT with zero liabilities: %+v", r)
	}
	if r := got["SOL"]; r.Liabilities.Sign() != 0 || r.Reserves.Int64() != 5 {
		t.Errorf("SOL %+v", r)
	}
}

func TestBigBalances(t *testing.T) {
	root := sumtree.Root{Assets: []string{"ETH"}, Totals: sumtree.Amounts{1}}
	f := load(t, `{"addresses":[
		{"asset":"ETH","address":"e1","balance":"18446744073709551615"},
		{"asset":"ETH","address":"e2","balance":"18446744073709551615"}
	]}`)
	rows, err := Coverage(root, f)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Reserves.String() != "36893488147419103230" {
		t.Fatalf("got %s", rows[0].Reserves)
	}
}

func TestTotalsRejects(t *testing.T) {
	cases := map[string]string{
		"negative":   `{"addresses":[{"asset":"BTC","address":"a","balance":"-1"}]}`,
		"not number": `{"addresses":[{"asset":"BTC","address":"a","balance":"1e8"}]}`,
		"duplicate":  `{"addresses":[{"asset":"BTC","address":"a","balance":"1"},{"asset":"BTC","address":"a","balance":"1"}]}`,
		"no address": `{"addresses":[{"asset":"BTC","balance":"1"}]}`,
	}
	for name, s := range cases {
		if _, err := load(t, s).Totals(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := Load(strings.NewReader(`{"addreses":[]}`)); err == nil {
		t.Error("unknown field accepted")
	}
}
