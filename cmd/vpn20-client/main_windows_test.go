//go:build windows

package main

import (
	"bytes"
	"crypto/rand"
	"golang.org/x/sys/windows/svc"
	"testing"
	"time"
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

func TestServiceWaitsForPairing(t *testing.T) {
	previous := clientDataDirectory
	dir := t.TempDir()
	clientDataDirectory = func() string { return dir }
	t.Cleanup(func() { clientDataDirectory = previous })
	requests := make(chan svc.ChangeRequest, 1)
	states := make(chan svc.Status, 8)
	done := make(chan uint32, 1)
	go func() { _, code := (clientService{}).Execute(nil, requests, states); done <- code }()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	running := false
	for !running {
		select {
		case state := <-states:
			running = state.State == svc.Running
		case code := <-done:
			t.Fatalf("unpaired service exited %d", code)
		case <-timer.C:
			t.Fatal("unpaired service failed to start")
		}
	}
	requests <- svc.ChangeRequest{Cmd: svc.Stop}
	select {
	case code := <-done:
		if code != 0 {
			t.Fatal("service failed to stop")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("service stop timed out")
	}
}
