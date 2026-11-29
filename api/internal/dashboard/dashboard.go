// Package dashboard defines the GET /v1/dashboard response (see contract/),
// decodes and validates it, and serves it over HTTP.
//
// Money is integer cents. Totals are never stored: they are computed from the
// rows, and allocation components are a breakdown that is not added again.
package dashboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"
)

// SchemaVersion is the contract version this package understands.
const SchemaVersion = 1

type Dashboard struct {
	SchemaVersion int        `json:"schemaVersion"`
	GeneratedAt   time.Time  `json:"generatedAt"`
	DataLabel     string     `json:"dataLabel"`
	Balances      Balances   `json:"balances"`
	Spending      Spending   `json:"spending"`
	Allocation    Allocation `json:"allocation"`
}

type Balances struct {
	Accounts []Account `json:"accounts"`
}

type Account struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	BalanceCents int64  `json:"balanceCents"`
}

type Spending struct {
	PeriodLabel string     `json:"periodLabel"`
	Categories  []Category `json:"categories"`
}

type Category struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AmountCents int64  `json:"amountCents"`
}

type Allocation struct {
	PeriodLabel string          `json:"periodLabel"`
	Rows        []AllocationRow `json:"rows"`
}

type AllocationRow struct {
	ID          string      `json:"id"`
	Account     string      `json:"account"`
	AmountCents int64       `json:"amountCents"`
	Purpose     string      `json:"purpose"`
	Components  []Component `json:"components,omitempty"`
}

type Component struct {
	Label       string `json:"label"`
	AmountCents int64  `json:"amountCents"`
}

// Decode parses one dashboard document. Unknown fields are an error, matching
// additionalProperties: false in the schema.
func Decode(r io.Reader) (Dashboard, error) {
	var d Dashboard
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return Dashboard{}, fmt.Errorf("decode: %w", err)
	}
	if dec.More() {
		return Dashboard{}, errors.New("decode: unexpected data after the JSON object")
	}
	return d, nil
}

// Parse decodes and validates.
func Parse(data []byte) (Dashboard, error) {
	d, err := Decode(bytes.NewReader(data))
	if err != nil {
		return Dashboard{}, err
	}
	if err := d.Validate(); err != nil {
		return Dashboard{}, err
	}
	return d, nil
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ValidationError lists every problem found, each prefixed with its JSON path.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	msg := "invalid dashboard:"
	for _, p := range e.Problems {
		msg += "\n  " + p
	}
	return msg
}

// Validate checks the rules from contract/README.md, including the ones JSON
// Schema can't express: unique ids per list and components no larger than
// their row.
func (d Dashboard) Validate() error {
	var v validator
	if d.SchemaVersion != SchemaVersion {
		v.add("schemaVersion", "must be %d, got %d", SchemaVersion, d.SchemaVersion)
	}
	if d.GeneratedAt.IsZero() {
		v.add("generatedAt", "is required")
	}
	v.text("dataLabel", d.DataLabel)

	ids := map[string]bool{}
	for i, a := range d.Balances.Accounts {
		p := fmt.Sprintf("balances.accounts[%d]", i)
		v.id(p+".id", a.ID, ids)
		v.text(p+".name", a.Name)
		v.cents(p+".balanceCents", a.BalanceCents)
	}

	v.text("spending.periodLabel", d.Spending.PeriodLabel)
	ids = map[string]bool{}
	for i, c := range d.Spending.Categories {
		p := fmt.Sprintf("spending.categories[%d]", i)
		v.id(p+".id", c.ID, ids)
		v.text(p+".name", c.Name)
		v.cents(p+".amountCents", c.AmountCents)
	}

	v.text("allocation.periodLabel", d.Allocation.PeriodLabel)
	if len(d.Allocation.Rows) == 0 {
		v.add("allocation.rows", "must have at least one row")
	}
	ids = map[string]bool{}
	for i, r := range d.Allocation.Rows {
		p := fmt.Sprintf("allocation.rows[%d]", i)
		v.id(p+".id", r.ID, ids)
		v.text(p+".account", r.Account)
		v.text(p+".purpose", r.Purpose)
		v.cents(p+".amountCents", r.AmountCents)
		if r.Components != nil && len(r.Components) == 0 {
			v.add(p+".components", "must have at least one component when present")
		}
		var sum int64
		for j, c := range r.Components {
			cp := fmt.Sprintf("%s.components[%d]", p, j)
			v.text(cp+".label", c.Label)
			v.cents(cp+".amountCents", c.AmountCents)
			sum += c.AmountCents
		}
		if sum > r.AmountCents {
			v.add(p+".components", "add up to %d cents, more than the row's %d", sum, r.AmountCents)
		}
	}

	if len(v.problems) > 0 {
		return &ValidationError{Problems: v.problems}
	}
	return nil
}

type validator struct{ problems []string }

func (v *validator) add(path, format string, args ...any) {
	v.problems = append(v.problems, path+": "+fmt.Sprintf(format, args...))
}

func (v *validator) text(path, s string) {
	if s == "" {
		v.add(path, "is required")
	}
}

func (v *validator) cents(path string, c int64) {
	if c < 0 {
		v.add(path, "must be >= 0, got %d", c)
	}
}

func (v *validator) id(path, id string, seen map[string]bool) {
	switch {
	case !idPattern.MatchString(id):
		v.add(path, "%q must match %s", id, idPattern)
	case seen[id]:
		v.add(path, "duplicate id %q", id)
	}
	seen[id] = true
}

// AllocationTotal is the sum of the allocation rows. Components are not added.
func (d Dashboard) AllocationTotal() int64 {
	var t int64
	for _, r := range d.Allocation.Rows {
		t += r.AmountCents
	}
	return t
}

// BalanceTotal is the sum of all account balances.
func (d Dashboard) BalanceTotal() int64 {
	var t int64
	for _, a := range d.Balances.Accounts {
		t += a.BalanceCents
	}
	return t
}

// SpendingTotal is the sum of all spending categories.
func (d Dashboard) SpendingTotal() int64 {
	var t int64
	for _, c := range d.Spending.Categories {
		t += c.AmountCents
	}
	return t
}
