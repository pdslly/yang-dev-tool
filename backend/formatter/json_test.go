package formatter

import "testing"

func TestJSONService(t *testing.T) {
	svc := NewJSONService()

	formatted, err := svc.Format(`{"b":1,"a":2}`, 2, true)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}
	want := "{\n  \"a\": 2,\n  \"b\": 1\n}"
	if formatted != want {
		t.Fatalf("got %q, want %q", formatted, want)
	}

	minified, err := svc.Minify("{\n  \"a\": 1\n}")
	if err != nil || minified != `{"a":1}` {
		t.Fatalf("Minify unexpected: %q, err=%v", minified, err)
	}

	if _, err := svc.Validate("{invalid"); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}
