package dashboard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func get(t *testing.T, h http.Handler, method string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, "/v1/dashboard", nil))
	return rec
}

func TestHandlerOK(t *testing.T) {
	rec := get(t, Handler{Load: FileLoader(fixturePath), Log: quiet}, http.MethodGet)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestHandlerHead(t *testing.T) {
	rec := get(t, Handler{Load: FileLoader(fixturePath), Log: quiet}, http.MethodHead)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD: status %d, %d body bytes", rec.Code, rec.Body.Len())
	}
}

func TestHandlerMethodNotAllowed(t *testing.T) {
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec := get(t, Handler{Load: FileLoader(fixturePath), Log: quiet}, m)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status = %d, want 405", m, rec.Code)
		}
		if a := rec.Header().Get("Allow"); a != "GET, HEAD" {
			t.Errorf("%s: Allow = %q", m, a)
		}
	}
}

// An edit to the fixture is served on the next request, with no restart.
func TestFixtureEditServedWithoutRestart(t *testing.T) {
	path := writeTemp(t, readFixture(t))
	h := Handler{Load: FileLoader(path), Log: quiet}

	total := func() int64 {
		rec := get(t, h, http.MethodGet)
		d, err := Parse(rec.Body.Bytes())
		if err != nil {
			t.Fatalf("response did not parse: %v", err)
		}
		return d.AllocationTotal()
	}
	if got := total(); got != 361600 {
		t.Fatalf("before edit: total = %d, want 361600", got)
	}

	edited := mutate(t, func(m map[string]any) { at(m, "allocation", "rows", 2)["amountCents"] = 37500 })
	if err := os.WriteFile(path, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := total(); got != 340000 {
		t.Fatalf("after capone -> 37500: total = %d, want 340000", got)
	}
}

func TestHandlerInvalidFixture(t *testing.T) {
	bad := mutate(t, func(m map[string]any) { at(m, "allocation", "rows", 0)["amountCents"] = -1 })
	rec := get(t, Handler{Load: FileLoader(writeTemp(t, bad)), Log: quiet}, http.MethodGet)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body is not JSON: %s", rec.Body)
	}
	if !strings.Contains(body["error"], "allocation.rows[0].amountCents") {
		t.Errorf("error = %q, want it to name the bad field", body["error"])
	}
}

func TestHandlerLoadErrorHidesDetails(t *testing.T) {
	secret := "/private/path/s3://bucket/key"
	h := Handler{Load: func(context.Context) ([]byte, error) { return nil, errors.New("open " + secret) }, Log: quiet}
	rec := get(t, h, http.MethodGet)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Errorf("response leaks loader detail: %s", rec.Body)
	}
}

func TestLogRequestsOneLine(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	h := LogRequests(Handler{Load: FileLoader(fixturePath), Log: quiet}, log)
	get(t, h, http.MethodPost)
	out := strings.TrimSpace(buf.String())
	if strings.Count(out, "\n") != 0 || !strings.Contains(out, "method=POST") || !strings.Contains(out, "status=405") {
		t.Errorf("log = %q", out)
	}
}

// Golden contract test: what the handler actually sends must match the schema
// and carry exactly the fixture's data. This catches a wrong JSON tag or a
// field dropped when the fixture is decoded into Go structs and re-encoded.
func TestGoldenResponseMatchesContract(t *testing.T) {
	rec := get(t, Handler{Load: FileLoader(fixturePath), Log: quiet}, http.MethodGet)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	if err := loadSchema(t).Validate(decodeAny(t, rec.Body.Bytes())); err != nil {
		t.Errorf("response does not match contract/dashboard.schema.json:\n%v", err)
	}

	got, want := decodeAny(t, rec.Body.Bytes()), decodeAny(t, readFixture(t))
	if !reflect.DeepEqual(got, want) {
		gb, _ := json.MarshalIndent(got, "", "  ")
		t.Errorf("response differs from the fixture:\n%s", gb)
	}
}
