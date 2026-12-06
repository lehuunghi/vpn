//go:build windows

package main

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func TestDPAPIProfileRoundTrip(t *testing.T) {
	clear := make([]byte, 128)
	if _, err := rand.Read(clear); err != nil {
		t.Fatal(err)
	}
	encrypted, err := crypt(clear, false)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, clear) {
		t.Fatal("profile persisted as plaintext")
	}
	got, err := crypt(encrypted, true)
	if err != nil || !bytes.Equal(got, clear) {
		t.Fatal("profile could not be recovered", err)
	}
	encrypted[len(encrypted)/2] ^= 0x7f
	if _, err = crypt(encrypted, true); err == nil {
		t.Fatal("tampered DPAPI blob accepted")
	}
	if _, err = crypt(nil, false); err == nil {
		t.Fatal("empty profile accepted")
	}
}
