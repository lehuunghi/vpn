package update

import (
	"strings"
	"testing"
)

func TestClientPackagesNeverSelectServerOrUnverifiedAssets(t *testing.T) {
	for _, platform := range [][2]string{{"windows", "amd64"}, {"linux", "amd64"}, {"linux", "arm64"}, {"darwin", "amd64"}, {"darwin", "arm64"}} {
		os, arch := platform[0], platform[1]
		name := ClientAssetName("1.8.1", os, arch)
		good := Release{Tag: "v1.8.1", Assets: []Asset{{Name: name, URL: "https://github.com/lehuunghi/vpn/releases/download/v1.8.1/" + name, Digest: "sha256:" + strings.Repeat("a", 64), Size: 123}}}
		if c := clientCandidate([]Release{good}, "1.8.0", os, arch, false); c == nil || c.Asset.Name != name {
			t.Fatal("correct Client package missing", os, arch)
		}
		if clientCandidate([]Release{good}, "1.8.1", os, arch, false) != nil {
			t.Fatal("reinstalled same version")
		}
		if clientCandidate([]Release{good}, "1.8.1", os, arch, true) == nil {
			t.Fatal("rollback installer not found")
		}
		for _, change := range []func(*Release){func(r *Release) { r.Draft = true }, func(r *Release) { r.Prerelease = true }, func(r *Release) { r.Assets[0].URL = "https://attacker.invalid/payload" }, func(r *Release) { r.Assets[0].Digest = "" }, func(r *Release) { r.Assets[0].Name = strings.Replace(name, "Client", "Server", 1) }, func(r *Release) { r.Assets[0].Size = 256<<20 + 1 }} {
			bad := good
			bad.Assets = append([]Asset(nil), good.Assets...)
			change(&bad)
			if clientCandidate([]Release{bad}, "1.8.0", os, arch, false) != nil {
				t.Fatal("unsafe/incomplete release selected", os, arch)
			}
		}
	}
}
