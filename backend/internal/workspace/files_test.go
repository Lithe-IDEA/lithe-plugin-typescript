package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestInstanceDirRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app")
	if err := os.Mkdir(app, 0755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	for _, instance := range []string{"../outside", "escape", `..\\outside`, "/outside"} {
		if got, err := InstanceDir(root, instance); err == nil {
			t.Errorf("InstanceDir(%q) = %q, want an error", instance, got)
		}
	}
	if got, err := InstanceDir(root, "app"); err != nil || got != app {
		t.Fatalf("InstanceDir(app) = %q, %v", got, err)
	}
	if _, err := InstanceDir("relative", "app"); !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("relative workspace error = %v", err)
	}
}

func TestReadDocumentRejectsNonRegularAndOversizeFiles(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.Mkdir("dir", 0755); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("large.json", make([]byte, maxModelFile+1), 0644); err != nil {
		t.Fatal(err)
	}
	var dst any
	for _, name := range []string{"dir", "large.json"} {
		if err := ReadDocument(root, name, &dst); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("ReadDocument(%q) error = %v, want fs.ErrInvalid", name, err)
		}
	}
}
