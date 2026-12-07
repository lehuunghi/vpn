//go:build darwin

package wg

import (
	"errors"
	"log/slog"
)

func KernelAvailable() bool { return false }
func NewKernel(string, *slog.Logger) (Backend, error) {
	return nil, errors.New("macOS uses the userspace relay backend")
}

// The userspace router forwards authenticated peers through host sockets,
// without changing the Mac's global forwarding/NAT settings.
func NewUserspace(name string, log *slog.Logger) (Backend, error) { return NewRelay(name, log) }
