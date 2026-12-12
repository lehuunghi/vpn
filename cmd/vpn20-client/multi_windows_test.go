//go:build windows

package main

import (
	"fmt"
	"os"
	"testing"
)

func TestAddServerKeepsRunningTunnelAndIndependentPreferences(t *testing.T) {
	oldDir := clientDataDirectory
	dir := t.TempDir()
	clientDataDirectory = func() string { return dir }
	defer func() { clientDataDirectory = oldDir }()
	if e := saveProfile(profile{Address: "first", Identity: "first-key", Config: "first-config", LocalLAN: "192.168.88.0/24", Internet: true}); e != nil {
		t.Fatal(e)
	}
	c, e := readCollection()
	if e != nil {
		t.Fatal(e)
	}
	c.Active = c.Selected
	c.LastConnected = c.Selected
	first := c.Selected
	if e = writeCollection(c); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(configPath(), []byte("active-tunnel"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = addPairedDevice(profile{Name: "Office", Address: "second", Identity: "second-key", Config: "second-config"}); e != nil {
		t.Fatal(e)
	}
	c, e = readCollection()
	if e != nil || len(c.Servers) != 2 || c.Selected == first || c.Active != first || c.LastConnected != first {
		t.Fatal("add changed active session", e)
	}
	b, _ := os.ReadFile(configPath())
	if string(b) != "active-tunnel" {
		t.Fatal("adding server changed the tunnel file")
	}
	second, e := readProfile()
	if e != nil || second.Internet || second.LocalLAN != "" {
		t.Fatal("options leaked between servers")
	}
	if e = selectServer(first); e != nil {
		t.Fatal(e)
	}
	p, e := readProfile()
	if e != nil || !p.Internet || p.LocalLAN != "192.168.88.0/24" {
		t.Fatal("old preferences lost")
	}
	c.Active, c.Selected, c.LastConnected = second.ID, second.ID, first
	if e = writeCollection(c); e != nil {
		t.Fatal(e)
	}
	resumed, e := readResumeProfile()
	if e != nil || resumed.ID != first {
		t.Fatal("boot did not restore last successful server")
	}
}

func TestRemoveServerStopsOnlyActiveAndRemovesPrivateTunnelFile(t *testing.T) {
	oldDir := clientDataDirectory
	dir := t.TempDir()
	clientDataDirectory = func() string { return dir }
	defer func() { clientDataDirectory = oldDir }()
	if err := saveProfile(profile{ID: "active", Address: "first", Identity: "first-key", Config: "first-config"}); err != nil {
		t.Fatal(err)
	}
	c, _ := readCollection()
	c.Active = "active"
	c.LastConnected = "active"
	if err := writeCollection(c); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath(), []byte("private-tunnel"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := addPairedDevice(profile{Address: "second", Identity: "second-key", Config: "second-config"}); err != nil {
		t.Fatal(err)
	}
	p, _ := readProfile()
	stops := 0
	stop := func() error { stops++; return nil }
	if err := removeServer(p.ID, stop); err != nil {
		t.Fatal(err)
	}
	if stops != 0 {
		t.Fatal("inactive removal stopped VPN")
	}
	if p, e := readProfile(); e != nil || p.Identity != "first-key" {
		t.Fatal("remaining identity changed")
	}
	if err := removeServer("active", stop); err != nil {
		t.Fatal(err)
	}
	if stops != 1 {
		t.Fatal("active removal did not stop VPN")
	}
	if _, e := os.Stat(configPath()); !os.IsNotExist(e) {
		t.Fatal("private tunnel file remained")
	}
	if _, e := readResumeProfile(); !os.IsNotExist(e) {
		t.Fatal("automatic resume remained after removal")
	}
	c, _ = readCollection()
	if len(c.Servers) != 0 {
		t.Fatal("server remained")
	}
}

func TestConcurrentServiceAndEnrollmentKeepEveryProfile(t *testing.T) {
	oldDir := clientDataDirectory
	dir := t.TempDir()
	clientDataDirectory = func() string { return dir }
	defer func() { clientDataDirectory = oldDir }()
	if err := saveProfile(profile{Address: "first", Identity: "first-key", Config: "first-config"}); err != nil {
		t.Fatal(err)
	}
	c, err := readCollection()
	if err != nil {
		t.Fatal(err)
	}
	first := c.Selected
	c.Active = first
	if err := writeCollection(c); err != nil {
		t.Fatal(err)
	}
	markConnected("stale-service")
	c, _ = readCollection()
	if c.LastConnected != "" {
		t.Fatal("stale service changed successful server")
	}
	errors := make(chan error, 11)
	for i := 0; i < 10; i++ {
		go func(i int) {
			errors <- addPairedDevice(profile{Address: fmt.Sprintf("server-%d", i), Identity: fmt.Sprintf("identity-%d", i), Config: "private-config"})
		}(i)
	}
	go func() { markConnected(first); errors <- nil }()
	for i := 0; i < 11; i++ {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
	}
	c, err = readCollection()
	if err != nil || len(c.Servers) != 11 || c.Active != first || c.LastConnected != first {
		t.Fatal("concurrent writers lost server data", err)
	}
}
