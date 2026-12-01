package encoding

import "testing"

func TestEncodingService(t *testing.T) {
	svc := NewEncodingService()

	b64 := svc.Base64Encode("DevBox 工具箱", false)
	dec, err := svc.Base64Decode(b64)
	if err != nil || dec != "DevBox 工具箱" {
		t.Fatalf("Base64 roundtrip failed: %q, err=%v", dec, err)
	}

	uEnc := svc.URLEncode("a b&c=1", true)
	uDec, err := svc.URLDecode(uEnc, true)
	if err != nil || uDec != "a b&c=1" {
		t.Fatalf("URL roundtrip failed: %q, err=%v", uDec, err)
	}

	// Valid JWT sample
	jwtToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkRldkJveCJ9.signature"
	jwtRes, err := svc.DecodeJWT(jwtToken)
	if err != nil || jwtRes.Signature != "signature" {
		t.Fatalf("JWT decode failed: %+v, err=%v", jwtRes, err)
	}

	uni := svc.UnicodeEncode("中文", false)
	if uni != `\u4e2d\u6587` {
		t.Fatalf("UnicodeEncode got %q", uni)
	}
	uniDec, err := svc.UnicodeDecode(uni)
	if err != nil || uniDec != "中文" {
		t.Fatalf("UnicodeDecode got %q, err=%v", uniDec, err)
	}
}
