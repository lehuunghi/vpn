// Command checkapk validates the actual ELF LOAD segments shipped in an APK.
package main

import (
	"archive/zip"
	"bytes"
	"debug/elf"
	"fmt"
	"io"
	"os"
	"strings"
)

func verify(path string) error {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer archive.Close()
	libraries := map[string]bool{}
	abis := map[string]bool{}
	for _, entry := range archive.File {
		if !strings.HasPrefix(entry.Name, "lib/") || !strings.HasSuffix(entry.Name, ".so") {
			continue
		}
		parts := strings.Split(entry.Name, "/")
		if len(parts) != 3 {
			return fmt.Errorf("unexpected native library path: %s", entry.Name)
		}
		libraries[entry.Name], abis[parts[1]] = true, true
		if parts[2] == "libwg-go.so" {
			return fmt.Errorf("second Go runtime is forbidden: %s", entry.Name)
		}
		r, err := entry.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return err
		}
		image, err := elf.NewFile(bytes.NewReader(data))
		if err != nil {
			return err
		}
		loads := 0
		for _, segment := range image.Progs {
			if segment.Type != elf.PT_LOAD {
				continue
			}
			loads++
			if segment.Align < 16384 || segment.Off%16384 != segment.Vaddr%16384 {
				return fmt.Errorf("%s: LOAD segment incompatible with 16 KB pages (alignment=%d)", entry.Name, segment.Align)
			}
		}
		if image.Class != elf.ELFCLASS64 || loads == 0 {
			return fmt.Errorf("expected loadable ELF64: %s", entry.Name)
		}
		fmt.Printf("16 KB ELF OK: %s\n", entry.Name)
	}
	if len(abis) == 0 {
		return fmt.Errorf("APK contains no native libraries")
	}
	for abi := range abis {
		for _, library := range []string{"libgojni.so"} {
			if !libraries["lib/"+abi+"/"+library] {
				return fmt.Errorf("missing %s for %s", library, abi)
			}
		}
	}
	fmt.Println("Verified:", path)
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: checkapk APK [APK ...]")
		os.Exit(1)
	}
	for _, path := range os.Args[1:] {
		if err := verify(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
