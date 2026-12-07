//go:build (linux && !android) || darwin

package main

import (
	"fmt"
	"github.com/lehuunghi/vpn/internal/clientapp"
	"os"
)

var version = "1.7.0-preview.1"

func main() {
	if err := clientapp.Main(os.Args[1:], version); err != nil {
		fmt.Fprintln(os.Stderr, "VPN20 Client:", err)
		os.Exit(1)
	}
}
