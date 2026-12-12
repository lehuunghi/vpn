package update

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

func ClientAssetName(version, goos, arch string) string {
	version = strings.TrimPrefix(version, "v")
	if !semver.IsValid("v"+version) || strings.ContainsAny(version, "/\\") {
		return ""
	}
	switch goos {
	case "windows":
		if arch == "amd64" {
			return "VPN20-Client-" + version + "-windows-x64-setup.exe"
		}
	case "linux":
		if arch == "amd64" || arch == "arm64" {
			return "VPN20-Client-" + version + "-linux-" + arch + ".tar.gz"
		}
	case "darwin":
		label := map[string]string{"amd64": "intel", "arm64": "arm64"}[arch]
		if label != "" {
			return "VPN20-Client-" + version + "-macos-" + label + ".pkg"
		}
	}
	return ""
}

func clientCandidate(releases []Release, current, goos, arch string, exact bool) *Candidate {
	var best *Candidate
	current = "v" + strings.TrimPrefix(current, "v")
	if !semver.IsValid(current) {
		return nil
	}
	for _, r := range releases {
		if r.Draft || r.Prerelease || !semver.IsValid(r.Tag) || semver.Prerelease(r.Tag) != "" {
			continue
		}
		if exact && r.Tag != current || !exact && semver.Compare(r.Tag, current) <= 0 {
			continue
		}
		if best != nil && semver.Compare(r.Tag, "v"+best.Version) <= 0 {
			continue
		}
		name := ClientAssetName(r.Tag, goos, arch)
		for _, a := range r.Assets {
			expected := "https://github.com/" + Repository + "/releases/download/" + r.Tag + "/" + name
			if name == "" || a.Name != name || a.URL != expected || a.Size <= 0 || a.Size > maxDownload {
				continue
			}
			if _, err := assetDigest(a); err != nil {
				continue
			}
			best = &Candidate{Version: strings.TrimPrefix(r.Tag, "v"), URL: "https://github.com/" + Repository + "/releases/tag/" + url.PathEscape(r.Tag), Asset: a}
		}
	}
	return best
}

// ClientRelease selects only complete stable Client packages from the fixed
// project repository. exact selects the old installer used for full rollback.
func ClientRelease(ctx context.Context, current, goos, arch string, exact bool) (*Candidate, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	endpoint := "https://api.github.com/repos/" + Repository + "/releases?per_page=50"
	if exact {
		if !semver.IsValid("v" + strings.TrimPrefix(current, "v")) {
			return nil, errors.New("invalid current Client version")
		}
		endpoint = "https://api.github.com/repos/" + Repository + "/releases/tags/v" + strings.TrimPrefix(current, "v")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "VPN20-Client/"+current)
	response, err := releaseClient().Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil, errors.New("cannot check stable Client releases")
	}
	var releases []Release
	decoder := json.NewDecoder(io.LimitReader(response.Body, 4<<20))
	if exact {
		var release Release
		err = decoder.Decode(&release)
		releases = []Release{release}
	} else {
		err = decoder.Decode(&releases)
	}
	if err != nil {
		return nil, err
	}
	return clientCandidate(releases, current, goos, arch, exact), nil
}

func DownloadClient(ctx context.Context, c *Candidate, destination, goos, arch string) error {
	if c == nil || c.Asset.Name != ClientAssetName(c.Version, goos, arch) || c.Asset.URL != "https://github.com/"+Repository+"/releases/download/v"+c.Version+"/"+c.Asset.Name {
		return errors.New("invalid Client release package")
	}
	if err := checkClientManifest(ctx, c); err != nil {
		return err
	}
	return (&Manager{client: releaseClient()}).download(ctx, c, destination)
}
