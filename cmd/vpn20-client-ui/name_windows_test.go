//go:build windows

package main

import (
	"runtime"
	"testing"
)

func TestNativeServerNameConfirmAndCancel(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ui := &clientUI{testing: true, nameTestChoice: 1}
	name, ok := ui.serverName()
	if !ok || name != "Văn phòng \"A\"" {
		t.Fatalf("name not preserved: %q %v", name, ok)
	}
	ui.nameTestChoice = 2
	if _, ok = ui.serverName(); ok {
		t.Fatal("cancel accepted enrollment")
	}
}
