// This CI-only harness exercises Android against the packet router used by the
// Windows server, without installing a Windows adapter on the developer host.
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"time"

	"github.com/lehuunghi/vpn/internal/config"
	"github.com/lehuunghi/vpn/internal/engine"
	"github.com/lehuunghi/vpn/internal/server"
	"github.com/lehuunghi/vpn/internal/store"
	"github.com/lehuunghi/vpn/internal/wg"
	"tailscale.com/envknob"
)

func run() error {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		return errors.New("relay fixture requires disposable CI")
	}
	envknob.Setenv("TS_DEBUG_ALWAYS_USE_DERP", "true")
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	cfg.ManageFirewall = false
	cfg.ManageSysctl = false
	// Force relayed host sockets to the fixture LAN source. A direct emulator
	// shortcut to the synthetic Internet/DNS aliases then has a different
	// source and is rejected by the fixture endpoint.
	cfg.Egress = "lo"
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	be, err := wg.NewRelay(cfg.Iface, log)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	eng := engine.New(cfg, st, be, log)
	if err = eng.Start(ctx); err != nil {
		return err
	}
	defer func() {
		timeout, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = eng.Stop(timeout)
	}()
	return server.New(cfg, eng, log).ListenAndServe(ctx)
}

func main() {
	if err := run(); err != nil {
		os.Stderr.WriteString("Android relay fixture failed\n")
		os.Exit(1)
	}
}
