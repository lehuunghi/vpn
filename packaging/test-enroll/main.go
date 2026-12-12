// Test-only enrollment probe. No device identity or private key is printed.
package main

import (
	"encoding/json"
	"fmt"
	"github.com/lehuunghi/vpn/internal/wg"
	"github.com/lehuunghi/vpn/mobile"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		panic("invite file required")
	}
	invite, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic("cannot read test invite")
	}
	key, err := wg.GeneratePrivateKey()
	if err != nil {
		panic("cannot create test key")
	}
	response, err := mobile.Enroll(string(invite), key.PublicKey().String(), mobile.NewIdentity())
	if err != nil {
		panic("test Tailcat enrollment failed")
	}
	var result struct {
		PeerID string `json:"peerId"`
		Config string `json:"config"`
	}
	if json.Unmarshal([]byte(response), &result) != nil || result.PeerID == "" || !strings.Contains(result.Config, "Endpoint = 127.0.0.1:51830") || strings.Contains(result.Config, "0.0.0.0/0") || strings.Contains(result.Config, "::/0") {
		panic("invalid enrolled split-tunnel profile")
	}
	output, _ := json.Marshal(map[string]string{"id": result.PeerID})
	fmt.Println(string(output))
}
