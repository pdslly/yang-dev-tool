package generator

import "testing"

func TestGeneratorService(t *testing.T) {
	svc := NewGeneratorService()

	uuids, err := svc.GenerateUUIDs(3, true, false)
	if err != nil || len(uuids) != 3 || len(uuids[0]) != 32 {
		t.Fatalf("GenerateUUIDs unexpected: %+v, err=%v", uuids, err)
	}

	strs, err := svc.GenerateRandomStrings(2, 16, "abc123")
	if err != nil || len(strs) != 2 || len(strs[0]) != 16 {
		t.Fatalf("GenerateRandomStrings unexpected: %+v, err=%v", strs, err)
	}
}
