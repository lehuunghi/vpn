package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/tailscale/tailcat"
)

// NetworkConfig returns only the authenticated server's published routes/DNS.
// It uses the data identity; invitations and dashboard access grant no rights.
func (s *Session) NetworkConfig() (string, error) { return networkConfig(s.c) }

// FetchNetworkConfig is used before the Windows service starts its UDP bridge.
func FetchNetworkConfig(address, identity string) (string, error) {
	c, err := newClient(address, identity)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return networkConfig(c)
}

func networkConfig(c *tailcat.Client) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, err := c.DialTCPPort(ctx, 51823)
	if err != nil {
		return "", errors.New("server network configuration unavailable")
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if json.NewEncoder(conn).Encode(map[string]int{"version": 1}) != nil {
		return "", errors.New("server network request failed")
	}
	var value struct {
		Version int      `json:"version"`
		Routes  []string `json:"routes"`
		DNS     string   `json:"dns"`
	}
	if json.NewDecoder(io.LimitReader(conn, 16384)).Decode(&value) != nil || value.Version != 1 || len(value.Routes) == 0 || len(value.Routes) > 64 || len(value.DNS) > 512 {
		return "", errors.New("invalid server network configuration")
	}
	b, _ := json.Marshal(value)
	return string(b), nil
}
