package project

import (
	"encoding/hex"
	"testing"
)

func TestSM4EncryptBlockStandardVector(t *testing.T) {
	key, _ := hex.DecodeString("0123456789abcdeffedcba9876543210")
	plain, _ := hex.DecodeString("0123456789abcdeffedcba9876543210")
	want := "681edf34d206965e86b3e94f536e4246"

	rk := sm4ExpandKey(key)
	out := make([]byte, 16)
	sm4EncryptBlock(rk, out, plain)
	if got := hex.EncodeToString(out); got != want {
		t.Fatalf("sm4 block mismatch: got %s want %s", got, want)
	}
}

func TestSM4EncryptHex(t *testing.T) {
	key := "#iSn##s$olu.@@sm"
	got, err := sm4EncryptHex(key, "0123456789abcdeffedcba9876543210")
	if err != nil {
		t.Fatalf("sm4EncryptHex failed: %v", err)
	}
	if len(got) != 96 {
		t.Fatalf("unexpected hex length: %d", len(got))
	}

	pkcs7Vector := "0123456789abcdeffedcba9876543210"
	block, err := sm4EncryptECB([]byte(key), []byte(pkcs7Vector))
	if err != nil {
		t.Fatalf("sm4EncryptECB failed: %v", err)
	}
	if len(block) != 48 {
		t.Fatalf("PKCS7 padded ECB length should be 48, got %d", len(block))
	}
}

func TestSM4EncryptHexShortInput(t *testing.T) {
	got, err := sm4EncryptHex("#iSn##s$olu.@@sm", "123123123")
	if err != nil {
		t.Fatalf("sm4EncryptHex failed: %v", err)
	}
	if len(got) != 32 {
		t.Fatalf("PKCS7 padded hex length should be 32, got %d", len(got))
	}
}

func TestSM4EncryptECBInvalidKey(t *testing.T) {
	if _, err := sm4EncryptECB([]byte("short"), []byte("x")); err == nil {
		t.Fatal("expected error for non-16-byte key")
	}
}
