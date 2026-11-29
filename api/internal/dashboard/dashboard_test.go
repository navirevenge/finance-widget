package dashboard

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fixturePath = "../../../contract/dashboard.sample.json"
	schemaPath  = "../../../contract/dashboard.schema.json"
)

func readFixture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// mutate decodes the fixture into a generic map, applies f, and re-encodes it.
// Tests use it to build broken variants of the real fixture.
func mutate(t *testing.T, f func(m map[string]any)) []byte {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(readFixture(t), &m); err != nil {
		t.Fatal(err)
	}
	f(m)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func at(m map[string]any, path ...any) map[string]any {
	var cur any = m
	for _, p := range path {
		switch k := p.(type) {
		case string:
			cur = cur.(map[string]any)[k]
		case int:
			cur = cur.([]any)[k]
		}
	}
	return cur.(map[string]any)
}

func TestFixtureDecodesAndValidates(t *testing.T) {
	d, err := Parse(readFixture(t))
	if err != nil {
		t.Fatalf("contract fixture is invalid: %v", err)
	}
	if got := len(d.Allocation.Rows); got != 4 {
		t.Errorf("allocation rows = %d, want 4", got)
	}
}

func TestAllocationTotalExcludesComponents(t *testing.T) {
	d, err := Parse(readFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.AllocationTotal(); got != 361600 {
		t.Errorf("AllocationTotal() = %d, want 361600", got)
	}
	// Robinhood has components 100000 + 50000; counting them again would give 511600.
	var rh *AllocationRow
	for i := range d.Allocation.Rows {
		if d.Allocation.Rows[i].ID == "rh" {
			rh = &d.Allocation.Rows[i]
		}
	}
	if rh == nil || len(rh.Components) != 2 {
		t.Fatalf("expected rh row with 2 components, got %+v", rh)
	}
}

func TestOtherTotals(t *testing.T) {
	d, err := Parse(readFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.BalanceTotal(); got != 248312+1284250+61845+38720 {
		t.Errorf("BalanceTotal() = %d", got)
	}
	if got := d.SpendingTotal(); got != 41250+18760+13480+21530+4297+22915 {
		t.Errorf("SpendingTotal() = %d", got)
	}
}

func TestValidationRules(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(m map[string]any)
		problem string // substring expected in the validation error
	}{
		{"negative balance", func(m map[string]any) { at(m, "balances", "accounts", 0)["balanceCents"] = -1 }, "balances.accounts[0].balanceCents: must be >= 0"},
		{"negative spending", func(m map[string]any) { at(m, "spending", "categories", 1)["amountCents"] = -5 }, "spending.categories[1].amountCents: must be >= 0"},
		{"negative allocation", func(m map[string]any) { at(m, "allocation", "rows", 2)["amountCents"] = -100 }, "allocation.rows[2].amountCents: must be >= 0"},
		{"negative component", func(m map[string]any) { at(m, "allocation", "rows", 1, "components", 0)["amountCents"] = -1 }, "allocation.rows[1].components[0].amountCents: must be >= 0"},
		{"duplicate account id", func(m map[string]any) { at(m, "balances", "accounts", 1)["id"] = "chase" }, `balances.accounts[1].id: duplicate id "chase"`},
		{"duplicate category id", func(m map[string]any) { at(m, "spending", "categories", 2)["id"] = "groceries" }, `spending.categories[2].id: duplicate id "groceries"`},
		{"duplicate row id", func(m map[string]any) { at(m, "allocation", "rows", 3)["id"] = "chase" }, `allocation.rows[3].id: duplicate id "chase"`},
		{"components exceed row", func(m map[string]any) { at(m, "allocation", "rows", 1, "components", 1)["amountCents"] = 50001 }, "allocation.rows[1].components: add up to 150001 cents, more than the row's 150000"},
		{"bad id format", func(m map[string]any) { at(m, "spending", "categories", 0)["id"] = "Groceries" }, `spending.categories[0].id: "Groceries" must match`},
		{"wrong schema version", func(m map[string]any) { m["schemaVersion"] = 2 }, "schemaVersion: must be 1, got 2"},
		{"empty purpose", func(m map[string]any) { at(m, "allocation", "rows", 0)["purpose"] = "" }, "allocation.rows[0].purpose: is required"},
		{"no allocation rows", func(m map[string]any) { at(m, "allocation")["rows"] = []any{} }, "allocation.rows: must have at least one row"},
		{"empty components", func(m map[string]any) { at(m, "allocation", "rows", 1)["components"] = []any{} }, "allocation.rows[1].components: must have at least one component"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(mutate(t, tc.mutate))
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("want ValidationError, got %v", err)
			}
			if !strings.Contains(err.Error(), tc.problem) {
				t.Errorf("error %q\ndoes not mention %q", err, tc.problem)
			}
		})
	}
}

func TestValidationReportsEveryProblem(t *testing.T) {
	_, err := Parse(mutate(t, func(m map[string]any) {
		m["schemaVersion"] = 9
		at(m, "balances", "accounts", 0)["balanceCents"] = -1
	}))
	var ve *ValidationError
	if !errors.As(err, &ve) || len(ve.Problems) != 2 {
		t.Fatalf("want 2 problems, got %v", err)
	}
}

func TestDecodeRejects(t *testing.T) {
	cases := map[string]func(m map[string]any){
		"unknown field":   func(m map[string]any) { at(m, "allocation", "rows", 0)["amontCents"] = 1 },
		"string amount":   func(m map[string]any) { at(m, "allocation", "rows", 2)["amountCents"] = "59100" },
		"fractional cent": func(m map[string]any) { at(m, "spending", "categories", 0)["amountCents"] = 412.5 },
		"bad timestamp":   func(m map[string]any) { m["generatedAt"] = "yesterday" },
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(mutate(t, f)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
	if _, err := Parse(append(readFixture(t), []byte(`{}`)...)); err == nil {
		t.Error("expected an error for trailing data")
	}
}

func writeTemp(t *testing.T, b []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "dashboard.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}
