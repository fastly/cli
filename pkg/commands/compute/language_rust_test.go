package compute

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCargoManifestRead(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    string
	}{
		{`version.workspace = true`, ""},
		{`version = { workspace = true }`, ""},
		{`version = "1.2.3"`, "1.2.3"},
	} {
		t.Run(tc.version, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), RustManifest)
			data := "[package]\nname = \"worker\"\n" + tc.version + "\n"
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}

			var m CargoManifest
			if err := m.Read(path); err != nil {
				t.Fatal(err)
			}
			if m.Package.Name != "worker" || m.Package.Version != tc.want {
				t.Errorf("got package %+v, want worker with version %q", m.Package, tc.want)
			}
		})
	}
}

func TestCargoManifestReadInvalidVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), RustManifest)
	data := "[package]\nname = \"worker\"\nversion.workspace = false\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	var m CargoManifest
	if err := m.Read(path); err == nil {
		t.Fatal("expected an error for a version table without workspace inheritance")
	}
}
