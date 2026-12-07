// Package clientprofile defines the versioned, private client profile collection.
// Storage encryption and operating-system networking are handled by callers.
package clientprofile

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Profile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	Identity string `json:"identity"`
	Config   string `json:"config,omitempty"`
	LocalLAN string `json:"localLanRoutes,omitempty"`
	Internet bool   `json:"internetViaServer,omitempty"`
	DNS      string `json:"dns,omitempty"`
}

type Collection struct {
	Version       int       `json:"version"`
	Selected      string    `json:"selected"`
	Active        string    `json:"active,omitempty"`
	LastConnected string    `json:"lastConnected,omitempty"`
	Servers       []Profile `json:"servers"`
}

func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func Empty() Collection { return Collection{Version: 2, Servers: []Profile{}} }
func Decode(data []byte) (Collection, error) {
	var c Collection
	if err := json.Unmarshal(data, &c); err != nil {
		return c, errors.New("invalid profile collection")
	}
	if c.Version == 2 {
		seen := map[string]bool{}
		for _, p := range c.Servers {
			if p.ID == "" || seen[p.ID] || p.Address == "" || p.Identity == "" {
				return c, errors.New("invalid saved server")
			}
			seen[p.ID] = true
		}
		if len(c.Servers) > 0 && !seen[c.Selected] {
			return c, errors.New("selected server is missing")
		}
		if c.Active != "" && !seen[c.Active] || c.LastConnected != "" && !seen[c.LastConnected] {
			return c, errors.New("connection server is missing")
		}
		return c, nil
	}
	if c.Version != 0 {
		return c, errors.New("unsupported profile version")
	}
	var p Profile
	if json.Unmarshal(data, &p) != nil || p.Address == "" || p.Identity == "" {
		return c, errors.New("invalid legacy profile")
	}
	p.ID = NewID()
	p.Name = "Server hiện có"
	return Collection{Version: 2, Selected: p.ID, Active: p.ID, LastConnected: p.ID, Servers: []Profile{p}}, nil
}
func (c *Collection) Find(id string) (Profile, error) {
	for _, p := range c.Servers {
		if p.ID == id {
			return p, nil
		}
	}
	return Profile{}, errors.New("server not found")
}
func (c *Collection) Put(p Profile) Profile {
	if p.ID == "" {
		p.ID = NewID()
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		p.Name = fmt.Sprintf("Server %d", len(c.Servers)+1)
	}
	for i, v := range c.Servers {
		if v.ID == p.ID {
			c.Servers[i] = p
			return p
		}
	}
	c.Servers = append(c.Servers, p)
	if c.Selected == "" {
		c.Selected = p.ID
	}
	return p
}
func (c *Collection) Select(id string) error {
	if _, err := c.Find(id); err != nil {
		return err
	}
	c.Selected = id
	return nil
}

// Remove forgets one local server without changing any other server's keys.
// Removing the active server clears automatic resume instead of switching VPNs.
func (c *Collection) Remove(id string) error {
	if _, err := c.Find(id); err != nil {
		return err
	}
	remaining := make([]Profile, 0, len(c.Servers)-1)
	for _, p := range c.Servers {
		if p.ID != id {
			remaining = append(remaining, p)
		}
	}
	c.Servers = remaining
	if c.Active == id {
		c.Active = ""
		c.LastConnected = ""
	}
	if c.LastConnected == id {
		c.LastConnected = ""
	}
	if c.Selected == id {
		c.Selected = c.Active
		if c.Selected == "" && len(c.Servers) > 0 {
			c.Selected = c.Servers[0].ID
		}
	}
	return nil
}
