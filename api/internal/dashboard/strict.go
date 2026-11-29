package dashboard

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// strictDecode decodes one JSON object into v, rejecting unknown fields and
// requiring every key in required. encoding/json would otherwise turn a missing
// "amountCents" into 0, which is a valid amount, so a typo could silently zero
// a number instead of failing.
//
// v must be a pointer to a type without its own UnmarshalJSON (callers pass an
// alias type) to avoid recursion.
func strictDecode(b []byte, v any, required ...string) error {
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		return err
	}
	for _, k := range required {
		if _, ok := keys[k]; !ok {
			return fmt.Errorf("missing required field %q", k)
		}
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func (d *Dashboard) UnmarshalJSON(b []byte) error {
	type plain Dashboard
	return strictDecode(b, (*plain)(d), "schemaVersion", "generatedAt", "dataLabel", "balances", "spending", "allocation")
}

func (x *Balances) UnmarshalJSON(b []byte) error {
	type plain Balances
	return strictDecode(b, (*plain)(x), "accounts")
}

func (x *Account) UnmarshalJSON(b []byte) error {
	type plain Account
	return strictDecode(b, (*plain)(x), "id", "name", "balanceCents")
}

func (x *Spending) UnmarshalJSON(b []byte) error {
	type plain Spending
	return strictDecode(b, (*plain)(x), "periodLabel", "categories")
}

func (x *Category) UnmarshalJSON(b []byte) error {
	type plain Category
	return strictDecode(b, (*plain)(x), "id", "name", "amountCents")
}

func (x *Allocation) UnmarshalJSON(b []byte) error {
	type plain Allocation
	return strictDecode(b, (*plain)(x), "periodLabel", "rows")
}

func (x *AllocationRow) UnmarshalJSON(b []byte) error {
	type plain AllocationRow
	return strictDecode(b, (*plain)(x), "id", "account", "amountCents", "purpose")
}

func (x *Component) UnmarshalJSON(b []byte) error {
	type plain Component
	return strictDecode(b, (*plain)(x), "label", "amountCents")
}
