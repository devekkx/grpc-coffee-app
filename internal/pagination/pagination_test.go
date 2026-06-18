package pagination

import "testing"

func TestEncodeDecodeRoundtrip(t *testing.T) {
	token := Encode(42)
	decoded, err := Decode(token)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if decoded.Offset != 42 {
		t.Errorf("expected offset 42, got %d", decoded.Offset)
	}
}

func TestDecode_InvalidToken(t *testing.T) {
	_, err := Decode("not-base64!!")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestEncode_ZeroOffset(t *testing.T) {
	token := Encode(0)
	decoded, _ := Decode(token)
	if decoded.Offset != 0 {
		t.Errorf("expected offset 0, got %d", decoded.Offset)
	}
}
