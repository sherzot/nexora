// Package runmonitor is the fixed-scope local read-only browser adapter.
package runmonitor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/sherzot/nexora/internal/platform/r1pilot"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"
)

type Config struct {
	R1Settings     string `json:"r1_settings"`
	TargetToken    string `json:"target_token"`
	AssetsManifest string `json:"assets_manifest"`
	AdminSocket    string `json:"admin_socket"`
}
type asset struct {
	Path        string `json:"path"`
	SHA256      string `json:"sha256"`
	ContentType string `json:"content_type"`
}
type assetManifest struct {
	Version int              `json:"version"`
	Files   map[string]asset `json:"files"`
}
type servedAsset struct {
	data        []byte
	contentType string
}

func privateDirectory(path string) bool {
	real, err := filepath.EvalSymlinks(path)
	if err != nil || real != path || !filepath.IsAbs(path) {
		return false
	}
	st, err := os.Lstat(path)
	if err != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
		return false
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	return ok && owner.Uid == uint32(os.Geteuid())
}
func privateFile(path string) bool {
	real, err := filepath.EvalSymlinks(path)
	if err != nil || real != path || !filepath.IsAbs(path) || !privateDirectory(filepath.Dir(path)) {
		return false
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 {
		return false
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	return ok && owner.Uid == uint32(os.Geteuid())
}
func boundedFile(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, ErrDenied
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > limit {
		return nil, ErrDenied
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, ErrDenied
	}
	return data, nil
}

// uniqueJSON rejects duplicate keys at every level before ordinary decoding.
func uniqueJSON(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(data))
	depth := 0
	var value func() bool
	value = func() bool {
		depth++
		defer func() { depth-- }()
		if depth > 16 {
			return false
		}
		token, err := d.Token()
		if err != nil {
			return false
		}
		switch token {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				key, err := d.Token()
				name, ok := key.(string)
				if err != nil || !ok || seen[name] {
					return false
				}
				seen[name] = true
				if !value() {
					return false
				}
			}
			end, err := d.Token()
			return err == nil && end == json.Delim('}')
		case json.Delim('['):
			for d.More() {
				if !value() {
					return false
				}
			}
			end, err := d.Token()
			return err == nil && end == json.Delim(']')
		}
		return true
	}
	if !value() {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}
func decode(data []byte, out any) error {
	if !uniqueJSON(data) {
		return ErrDenied
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
		return ErrDenied
	}
	return nil
}
func exactKeys(data []byte, keys ...string) bool {
	var obj map[string]json.RawMessage
	if json.Unmarshal(data, &obj) != nil || len(obj) != len(keys) {
		return false
	}
	for _, key := range keys {
		if _, ok := obj[key]; !ok {
			return false
		}
	}
	return true
}
func validSecret(value string) bool {
	data, err := hex.DecodeString(value)
	return err == nil && len(data) == 32 && hex.EncodeToString(data) == value && value != strings.Repeat("0", 64)
}
func LoadConfig(path string) (Config, error) {
	var c Config
	if !privateFile(path) {
		return c, ErrDenied
	}
	data, err := boundedFile(path, 32768)
	if err != nil || !exactKeys(data, "r1_settings", "target_token", "assets_manifest", "admin_socket") || decode(data, &c) != nil {
		return c, ErrDenied
	}
	if _, err = r1pilot.LoadSettings(c.R1Settings); err != nil {
		return Config{}, ErrDenied
	}
	if !validSecret(c.TargetToken) || !privateFile(c.AssetsManifest) || !validSocketPath(c.AdminSocket) {
		return Config{}, ErrDenied
	}
	return c, nil
}
func validSocketPath(path string) bool {
	return filepath.IsAbs(path) && filepath.Clean(path) == path && len(path) <= 103 && privateDirectory(filepath.Dir(path))
}
func loadAssets(path string) (map[string]servedAsset, error) {
	if !privateFile(path) {
		return nil, ErrDenied
	}
	data, err := boundedFile(path, 1<<20)
	var manifest assetManifest
	if err != nil || !exactKeys(data, "version", "files") || decode(data, &manifest) != nil || manifest.Version != 1 || len(manifest.Files) == 0 || len(manifest.Files) > 128 {
		return nil, ErrDenied
	}
	result := make(map[string]servedAsset, len(manifest.Files))
	total := 0
	for route, item := range manifest.Files {
		if !strings.HasPrefix(route, "/") || strings.ContainsAny(route, "?%\\#") || filepath.Clean(route) != route || route == "/" || strings.HasPrefix(route, "/api/") {
			return nil, ErrDenied
		}
		real, err := filepath.EvalSymlinks(item.Path)
		if err != nil || real != item.Path || !filepath.IsAbs(real) {
			return nil, ErrDenied
		}
		content, err := boundedFile(real, 16<<20)
		if err != nil {
			return nil, err
		}
		digest := sha256.Sum256(content)
		if hex.EncodeToString(digest[:]) != item.SHA256 {
			return nil, ErrDenied
		}
		switch item.ContentType {
		case "text/html", "text/css", "text/javascript", "application/javascript", "image/svg+xml", "image/png", "image/webp", "font/woff2":
		default:
			return nil, ErrDenied
		}
		total += len(content)
		if total > 64<<20 {
			return nil, ErrDenied
		}
		// Retain verified bytes, avoiding a filesystem substitution after admission.
		result[route] = servedAsset{data: content, contentType: item.ContentType}
	}
	if _, ok := result["/index.html"]; !ok {
		return nil, ErrDenied
	}
	return result, nil
}
