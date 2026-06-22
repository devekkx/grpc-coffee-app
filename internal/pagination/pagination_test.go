package pagination

import "testing"

func TestEncodeDecodeRoundtrip(t *testing.T) {
	for _, offset := range []int{0, 1, 10, 100, 9999} {
		token := Encode(offset)
		decoded, err := Decode(token)
		if err != nil { t.Fatalf("decode error at offset %d: %v", offset, err) }
		if decoded.Offset != offset { t.Errorf("expected %d, got %d", offset, decoded.Offset) }
	}
}

func TestDecode_InvalidBase64(t *testing.T) {
	_, err := Decode("not-base64!!")
	if err == nil { t.Error("expected error for invalid base64") }
}

func TestDecode_MalformedToken(t *testing.T) {
	import_b64 := "aW52YWxpZA==" // "invalid" in base64
	_, err := Decode(import_b64)
	if err == nil { t.Error("expected error for malformed token format") }
}
