package node

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWindowsNpmLauncher(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "node tools")
	cli := filepath.Join(dir, "node_modules", "npm", "bin", "npm-cli.js")
	if err := os.MkdirAll(filepath.Dir(cli), 0755); err != nil {
		t.Fatal(err)
	}
	args := []string{"run", "start", "--", "a b", "x&y", "%PATH%"}
	shim := filepath.Join(dir, "npm.cmd")
	if _, err := windowsNpm(shim, args); err == nil {
		t.Fatal("missing CLI accepted")
	}
	if err := os.WriteFile(cli, nil, 0644); err != nil {
		t.Fatal(err)
	}
	got, err := windowsNpm(shim, args)
	if err != nil || !slices.Equal(got, append([]string{cli}, args...)) {
		t.Fatal(got, err)
	}
}
