package converter

import (
	"strings"
	"testing"
)

func TestConverterService(t *testing.T) {
	svc := NewConverterService()

	yml, err := svc.JSONToYAML(`{"name":"devbox","port":8080}`)
	if err != nil || !strings.Contains(yml, "name: devbox") {
		t.Fatalf("JSONToYAML failed: %q, err=%v", yml, err)
	}

	js, err := svc.YAMLToJSON(yml, 2)
	if err != nil || !strings.Contains(js, `"port": 8080`) {
		t.Fatalf("YAMLToJSON failed: %q, err=%v", js, err)
	}

	nb, err := svc.ConvertNumberBase("255", 10)
	if err != nil || nb.Hex != "FF" || nb.Binary != "11111111" {
		t.Fatalf("ConvertNumberBase failed: %+v, err=%v", nb, err)
	}
}
