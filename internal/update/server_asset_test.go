package update

import (
	"strings"
	"testing"
)

func TestWindowsUpdaterSelectsServerNeverClientAndKeepsLegacyCompatibility(t *testing.T) {
	r := releaseFixture("v1.5.1", "windows", "amd64")
	server := r.Assets[0]
	legacy := server
	legacy.Name = strings.Replace(server.Name, "VPN20-Server-", "VPN20-", 1)
	legacy.URL = strings.Replace(server.URL, server.Name, legacy.Name, 1)
	client := server
	client.Name = strings.Replace(server.Name, "VPN20-Server-", "VPN20-Client-", 1)
	client.URL = strings.Replace(server.URL, server.Name, client.Name, 1)
	r.Assets = []Asset{server, client, legacy}
	selected, err := chooseRelease([]Release{r}, "1.4.0", "windows", "amd64", false)
	if err != nil || selected == nil || selected.Asset.Name != server.Name {
		t.Fatalf("wrong server installer: %+v %v", selected, err)
	}
	r.Assets = []Asset{client}
	if selected, _ := chooseRelease([]Release{r}, "1.4.0", "windows", "amd64", false); selected != nil {
		t.Fatal("Client installer offered to Server")
	}
	r.Assets = []Asset{legacy}
	if selected, _ := chooseRelease([]Release{r}, "1.4.0", "windows", "amd64", false); selected == nil || selected.Asset.Name != legacy.Name {
		t.Fatal("legacy Server installer compatibility lost")
	}
}
