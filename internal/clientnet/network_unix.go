//go:build (linux && !android) || darwin

// Package clientnet owns only VPN20's interface, routes and DNS changes.
package clientnet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/lehuunghi/vpn/internal/clientprofile"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Command struct {
	Name string
	Args []string
}
type Network struct {
	Dir  string
	undo []Command
}

func Run(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, name, args...).Output()
	if e != nil {
		return "", fmt.Errorf("network command failed: %s: %w", name, e)
	}
	return strings.TrimSpace(string(out)), nil
}
func (n *Network) save() error {
	b, e := json.Marshal(n.undo)
	if e != nil {
		return e
	}
	return clientprofile.PrivateWrite(filepath.Join(n.Dir, "network-undo.json"), b)
}
func (n *Network) Apply(name string, args []string, undo Command) error {
	// Journal before mutation so recovery also covers process termination.
	n.undo = append(n.undo, undo)
	if e := n.save(); e != nil {
		return e
	}
	_, e := Run(name, args...)
	var exit *exec.ExitError
	if errors.As(e, &exit) && exit.ProcessState.Exited() {
		// A rejected atomic command (for example EEXIST from route add)
		// did not create a resource that this daemon owns. Never run its
		// undo against a pre-existing route belonging to another program.
		n.undo = n.undo[:len(n.undo)-1]
		if saveErr := n.save(); saveErr != nil {
			return errors.Join(e, saveErr)
		}
	}
	return e
}
func (n *Network) Recover() error {
	b, e := os.ReadFile(filepath.Join(n.Dir, "network-undo.json"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if e = json.Unmarshal(b, &n.undo); e != nil {
		return e
	}
	return n.Close()
}
func (n *Network) Close() error {
	var failed []Command
	for i := len(n.undo) - 1; i >= 0; i-- {
		c := n.undo[i]
		if c.Name != "" {
			// In particular, do not ask Darwin to delete a route after its
			// utun disappeared: route(8) may match another interface by prefix.
			if ignorableCleanup(c) {
				continue
			}
			if _, e := Run(c.Name, c.Args...); e != nil && !ignorableCleanup(c) {
				failed = append([]Command{c}, failed...)
			}
		}
	}
	n.undo = failed
	if len(failed) > 0 {
		_ = n.save()
		return errors.New("cannot restore network settings; restart VPN20 Client to retry recovery")
	}
	e := os.Remove(filepath.Join(n.Dir, "network-undo.json"))
	if os.IsNotExist(e) {
		return nil
	}
	return e
}
