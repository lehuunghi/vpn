//go:build (linux && !android) || darwin

package clientupdate

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestClientArchiveRejectsTraversalLinksAndKeepsExecutable(t *testing.T) {
	for _, name := range []string{"../escape", "/absolute", "link", "vpn20-client"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "package.tar.gz")
			f, _ := os.Create(path)
			gz := gzip.NewWriter(f)
			w := tar.NewWriter(gz)
			kind := byte(tar.TypeReg)
			if name == "link" {
				kind = tar.TypeSymlink
			}
			header := &tar.Header{Name: name, Mode: 0755, Typeflag: kind, Linkname: "/outside", Size: 3}
			if kind == tar.TypeSymlink {
				header.Size = 0
			}
			w.WriteHeader(header)
			if kind == tar.TypeReg {
				w.Write([]byte("app"))
			}
			w.Close()
			gz.Close()
			f.Close()
			dest := t.TempDir()
			err := extractPackage(path, dest)
			if name != "vpn20-client" {
				if err == nil {
					t.Fatal("unsafe archive accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(filepath.Join(dest, name))
			if err != nil || info.Mode().Perm()&0100 == 0 {
				t.Fatal("installed package binary lost executable permission")
			}
		})
	}
}
