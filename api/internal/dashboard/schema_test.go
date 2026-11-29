package dashboard

import (
	"bytes"
	"os"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func loadSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	f, err := os.Open(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat() // check "date-time" instead of treating format as a hint
	if err := c.AddResource("dashboard.schema.json", doc); err != nil {
		t.Fatal(err)
	}
	s, err := c.Compile("dashboard.schema.json")
	if err != nil {
		t.Fatalf("schema does not compile: %v", err)
	}
	return s
}

// decodeAny decodes JSON the way the schema library expects (numbers as
// json.Number, so 412.5 is not silently treated as an integer).
func decodeAny(t *testing.T, b []byte) any {
	t.Helper()
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSchemaAcceptsFixture(t *testing.T) {
	if err := loadSchema(t).Validate(decodeAny(t, readFixture(t))); err != nil {
		t.Fatalf("fixture does not match schema: %v", err)
	}
}

// Each broken fixture must be rejected by the schema AND by the Go decoder or
// validation, so the CI check and the API agree on what is valid.
func TestSchemaAndGoRejectBrokenFixtures(t *testing.T) {
	schema := loadSchema(t)
	cases := map[string]func(m map[string]any){
		"misspelled field":     func(m map[string]any) { at(m, "allocation", "rows", 0)["amontCents"] = 1 },
		"amount as string":     func(m map[string]any) { at(m, "allocation", "rows", 2)["amountCents"] = "59100" },
		"negative balance":     func(m map[string]any) { at(m, "balances", "accounts", 0)["balanceCents"] = -5 },
		"fractional cents":     func(m map[string]any) { at(m, "spending", "categories", 0)["amountCents"] = 412.5 },
		"missing purpose":      func(m map[string]any) { delete(at(m, "allocation", "rows", 3), "purpose") },
		"missing dataLabel":    func(m map[string]any) { delete(m, "dataLabel") },
		"wrong schemaVersion":  func(m map[string]any) { m["schemaVersion"] = 2 },
		"bad id":               func(m map[string]any) { at(m, "balances", "accounts", 0)["id"] = "Chase Checking" },
		"bad generatedAt":      func(m map[string]any) { m["generatedAt"] = "Nov 29" },
		"unknown top-level":    func(m map[string]any) { m["totalCents"] = 361600 },
		"empty components":     func(m map[string]any) { at(m, "allocation", "rows", 1)["components"] = []any{} },
		"component w/o amount": func(m map[string]any) { delete(at(m, "allocation", "rows", 1, "components", 0), "amountCents") },
		"account w/o balance":  func(m map[string]any) { delete(at(m, "balances", "accounts", 2), "balanceCents") },
		"row w/o amount":       func(m map[string]any) { delete(at(m, "allocation", "rows", 0), "amountCents") },
		"missing spending":     func(m map[string]any) { delete(m, "spending") },
		"unknown nested field": func(m map[string]any) { at(m, "spending")["total"] = 1 },
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			b := mutate(t, f)
			if err := schema.Validate(decodeAny(t, b)); err == nil {
				t.Error("schema accepted it")
			}
			if _, err := Parse(b); err == nil {
				t.Error("Go Parse accepted it")
			}
		})
	}
}
