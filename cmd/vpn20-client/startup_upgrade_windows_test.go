//go:build windows

package main

import (
	"bytes"
	"testing"
)

func TestServiceUpgradeKeepsInteractiveStartupOwner(t *testing.T) {
	program := `C:\Program Files\VPN20Client\vpn20-client-ui.exe`
	original := encodeTaskXML(scheduledTaskXML("S-1-5-21-1234-1001", program))
	if actual := startupDefinition(original, "S-1-5-18", program, 0); !bytes.Equal(actual, original) {
		t.Fatal("service upgrade replaced the logged-on user's startup task")
	}
	if actual := startupDefinition(nil, "S-1-5-18", program, 0); actual != nil {
		t.Fatal("created interactive SYSTEM task")
	}
	if actual := startupDefinition(nil, "S-1-5-21-1234-1001", program, 2); !bytes.Equal(actual, original) || !taskOwned(actual, program) {
		t.Fatal("interactive enable cannot restore its startup task")
	}
}
