package clientprofile

import (
	"encoding/json"
	"github.com/lehuunghi/vpn/internal/wg"
	"strings"
	"testing"
)

func TestMigrationRetainsIdentityAndPerServerOptions(t *testing.T) {
	old := Profile{Address: "old-address", Identity: "old-identity", Config: "old-config", LocalLAN: "192.168.88.0/24", Internet: true}
	b, _ := json.Marshal(old)
	c, e := Decode(b)
	if e != nil {
		t.Fatal(e)
	}
	first := c.Servers[0]
	if first.Config != old.Config || first.Identity != old.Identity || first.LocalLAN != old.LocalLAN || !first.Internet || c.Selected != first.ID || c.LastConnected != first.ID {
		t.Fatal("legacy secrets or preferences changed")
	}
	next := c.Put(Profile{Address: "new-address", Identity: "new-identity"})
	if next.Internet || next.LocalLAN != "" {
		t.Fatal("new server inherited previous options")
	}
	if e = c.Select(next.ID); e != nil {
		t.Fatal(e)
	}
	if c.LastConnected != first.ID || c.Active != first.ID {
		t.Fatal("selection changed active/recovery server")
	}
	b, _ = json.Marshal(c)
	restored, e := Decode(b)
	if e != nil || len(restored.Servers) != 2 || restored.Servers[0].Identity != old.Identity {
		t.Fatal("round trip lost a server", e)
	}
	if e = c.Select("missing"); e == nil || c.Selected != next.ID {
		t.Fatal("invalid selection committed")
	}
}

func TestRemovePreservesOtherKeysAndNeverChoosesAnotherVPN(t *testing.T) {
	c := Empty()
	a := c.Put(Profile{ID: "a", Address: "address-a", Identity: "private-a", Config: "config-a"})
	b := c.Put(Profile{ID: "b", Address: "address-b", Identity: "private-b", Config: "config-b"})
	c.Active, c.LastConnected, c.Selected = a.ID, a.ID, b.ID
	if err := c.Remove("missing"); err == nil || len(c.Servers) != 2 {
		t.Fatal("invalid deletion changed profiles")
	}
	if err := c.Remove(b.ID); err != nil {
		t.Fatal(err)
	}
	if c.Selected != a.ID || c.Active != a.ID || c.LastConnected != a.ID || c.Servers[0] != a {
		t.Fatal("inactive deletion changed active server or keys")
	}
	c.Put(b)
	if err := c.Remove(a.ID); err != nil {
		t.Fatal(err)
	}
	if c.Active != "" || c.LastConnected != "" || len(c.Servers) != 1 || c.Servers[0] != b {
		t.Fatal("active deletion left automatic resume or changed another profile")
	}
	if err := c.Remove(b.ID); err != nil || len(c.Servers) != 0 || c.Selected != "" {
		t.Fatal("last profile could not be removed")
	}
}
func sample(t *testing.T) Profile {
	t.Helper()
	priv, _ := wg.GeneratePrivateKey()
	server, _ := wg.GeneratePrivateKey()
	return Profile{Config: "[Interface]\nPrivateKey = " + priv.String() + "\nAddress = 10.8.0.2/32\n\n[Peer]\nPublicKey = " + server.PublicKey().String() + "\nAllowedIPs = 10.8.0.0/24, 192.168.1.0/24\nEndpoint = 127.0.0.1:51830\nPersistentKeepalive = 25\n"}
}
func TestConfigurationInternetAndUnsafeFields(t *testing.T) {
	p := sample(t)
	split, e := Parse(p)
	if e != nil || len(split.DNS) != 0 {
		t.Fatal(e)
	}
	p.Internet = true
	full, e := Parse(p)
	if e != nil {
		t.Fatal(e)
	}
	if len(full.DNS) == 0 || len(full.Addresses) != 2 || !strings.Contains(full.UAPI, "allowed_ip=::/0") {
		t.Fatal("full tunnel leaks IPv6 or lacks DNS")
	}
	p.Internet = false
	again, e := Parse(p)
	if e != nil || len(again.Addresses) != 1 || strings.Contains(again.UAPI, "allowed_ip=::/0") {
		t.Fatal("Internet option contaminated base config")
	}
	for _, bad := range []string{strings.Replace(p.Config, "127.0.0.1:51830", "1.2.3.4:51820", 1), p.Config + "PostUp = touch /tmp/nope\n", strings.Replace(p.Config, "10.8.0.0/24", "0.0.0.0/0", 1), p.Config + "PublicKey = invalid\n"} {
		p.Config = bad
		if _, e := Parse(p); e == nil {
			t.Fatal("accepted unsafe configuration")
		}
	}
}
