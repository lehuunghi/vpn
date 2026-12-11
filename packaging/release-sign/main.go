// release-sign generates the offline update key or signs installer metadata.
// The private key belongs outside the repository or in the CI secret store.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type asset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}
type manifest struct {
	Schema  int     `json:"schema"`
	Version string  `json:"version"`
	Assets  []asset `json:"assets"`
}

func run() error {
	generate := flag.Bool("generate", false, "Create a new offline signing key once")
	keyPath := flag.String("key", "", "Private key file outside the repository")
	publicPath := flag.String("public", "", "Public key output when generating")
	directory := flag.String("dir", "", "Release installer directory")
	version := flag.String("version", "", "Stable release version")
	flag.Parse()
	if *generate {
		if *keyPath == "" || *publicPath == "" {
			return errors.New("key and public paths required")
		}
		public, private, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		key, err := os.OpenFile(*keyPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = key.WriteString(base64.StdEncoding.EncodeToString(private) + "\n")
		closeErr := key.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		out, err := os.OpenFile(*publicPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		_, err = out.WriteString(hex.EncodeToString(public) + "\n")
		closeErr = out.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		fingerprint := sha256.Sum256(public)
		fmt.Printf("Created update verification key; public fingerprint: %x\n", fingerprint)
		return nil
	}
	raw := os.Getenv("VPN20_UPDATE_SIGNING_KEY_B64")
	if raw == "" {
		b, err := os.ReadFile(*keyPath)
		if err != nil {
			return err
		}
		raw = strings.TrimSpace(string(b))
	}
	private, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(private) != ed25519.PrivateKeySize {
		return errors.New("invalid update signing key")
	}
	if *directory == "" || *version == "" {
		return errors.New("release directory and version required")
	}
	data := manifest{Schema: 1, Version: *version}
	entries, err := os.ReadDir(*directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "VPN20-") || !(strings.HasSuffix(name, ".exe") || strings.HasSuffix(name, ".apk") || strings.HasSuffix(name, ".pkg") || strings.HasSuffix(name, ".tar.gz")) {
			continue
		}
		if !strings.Contains(name, "-"+*version+"-") {
			return fmt.Errorf("incorrect installer version: %s", name)
		}
		file, err := os.Open(filepath.Join(*directory, name))
		if err != nil {
			return err
		}
		sum := sha256.New()
		size, err := io.Copy(sum, file)
		file.Close()
		if err != nil {
			return err
		}
		data.Assets = append(data.Assets, asset{name, "sha256:" + hex.EncodeToString(sum.Sum(nil)), size})
	}
	if len(data.Assets) == 0 {
		return errors.New("no installers to sign")
	}
	sort.Slice(data.Assets, func(i, j int) bool { return data.Assets[i].Name < data.Assets[j].Name })
	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	signature := ed25519.Sign(ed25519.PrivateKey(private), body)
	if !ed25519.Verify(ed25519.PrivateKey(private).Public().(ed25519.PublicKey), body, signature) {
		return errors.New("signing key verification failed")
	}
	path := filepath.Join(*directory, "VPN20-updates.json")
	if err = os.WriteFile(path, body, 0644); err != nil {
		return err
	}
	if err = os.WriteFile(path+".sig", []byte(base64.StdEncoding.EncodeToString(signature)+"\n"), 0644); err != nil {
		return err
	}
	fmt.Printf("Signed %d release installers for %s\n", len(data.Assets), *version)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
