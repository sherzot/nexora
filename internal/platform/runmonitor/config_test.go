package runmonitor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func testAssets(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	content := []byte("<html>reviewed local asset</html>")
	file := filepath.Join(root, "index.html")
	if err = os.WriteFile(file, content, 0600); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(content)
	body, _ := json.Marshal(assetManifest{1, map[string]asset{"/index.html": {file, hex.EncodeToString(h[:]), "text/html"}}})
	manifest := filepath.Join(root, "assets.json")
	if err = os.WriteFile(manifest, body, 0600); err != nil {
		t.Fatal(err)
	}
	return manifest
}
func TestStrictJSONRejectsDuplicateUnknownAndNestedKeys(t *testing.T) {
	for _, raw := range []string{`{"version":1,"version":2,"files":{}}`, `{"version":1,"files":{"/x":{"path":"a","path":"b"}}}`, `{"version":1,"files":{},"extra":true}`, `{"version":1,"files":{}} {}`} {
		var manifest assetManifest
		if decode([]byte(raw), &manifest) == nil {
			t.Fatal("accepted", raw)
		}
	}
}
func TestAssetsAreVerifiedAndCachedWithoutPathSubstitution(t *testing.T) {
	path := testAssets(t)
	assets, err := loadAssets(path)
	if err != nil {
		data, _ := os.ReadFile(path)
		var parsed assetManifest
		decodeErr := decode(data, &parsed)
		st, _ := os.Stat(filepath.Dir(path))
		t.Fatalf("assets rejected: private=%v mode=%v decode=%v value=%#v err=%v", privateFile(path), st.Mode(), decodeErr, parsed, err)
	}
	original := string(assets["/index.html"].data)
	if err = os.WriteFile(filepath.Join(filepath.Dir(path), "index.html"), []byte("substitution"), 0600); err != nil {
		t.Fatal(err)
	}
	if string(assets["/index.html"].data) != original {
		t.Fatal("admitted bytes changed")
	}
	if _, err = loadAssets(path); err == nil {
		t.Fatal("mismatched hash admitted")
	}
}
func TestPrivateManifestSymlinkAndPublicPermissionsDeny(t *testing.T) {
	path := testAssets(t)
	link := filepath.Join(filepath.Dir(path), "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := loadAssets(link); err == nil {
		t.Fatal("symlink")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadAssets(path); err == nil {
		t.Fatal("public manifest")
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("invalid config accepted")
	}
}
