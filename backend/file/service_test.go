package file

import "testing"

func TestFileService(t *testing.T) {
	svc := NewFileService()
	res := svc.HashText("hello")
	if res.MD5 != "5d41402abc4b2a76b9719d911017c592" {
		t.Fatalf("unexpected MD5: %s", res.MD5)
	}
	if len(res.SHA256) != 64 {
		t.Fatalf("unexpected SHA256 length: %d", len(res.SHA256))
	}
}
