//go:build windows

package main

import (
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
