package node

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

func TestProject(t *testing.T) {
	root := t.TempDir()
	write := func(path, text string) {
		p := filepath.Join(root, "app", path)
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(text), 0644); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := Model(root, "../outside"); e == nil {
		t.Fatal("accepted parent")
	}
	write("package.json", `{"name":"demo","scripts":{"test":"node -v","build":"node -v","--version":"node -v"}}`)
	m, err := Model(root, "app")
	if err != nil || len(m.Projects) != 1 || m.Projects[0].Name != "demo" || len(m.Tasks) != 2 || m.Tasks[0].Name != "build" || m.Tasks[1].Name != "test" {
		t.Fatal(m, err)
	}
	write("package.json", "{")
	var coded *lithe.PluginError
	if _, e := Model(root, "app"); !errors.As(e, &coded) || coded.Code() != "package.unreadable" || strings.Contains(coded.Message(), root) {
		t.Fatal("malformed input", e)
	}
	if _, e := Model(root, "missing"); !errors.As(e, &coded) || coded.Code() != "project.invalidRoot" {
		t.Fatal("missing root", e)
	}
}

func TestToolIntegration(t *testing.T) {
	if os.Getenv("TEST_TOOL") == "" {
		t.Skip("set TEST_TOOL=1 for real tool")
	}
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	run := func(args ...string) {
		cmd := exec.CommandContext(ctx, "npm", args...)
		cmd.Dir = dir
		cmd.WaitDelay = time.Second
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"demo","scripts":{"sample":"node -v"}}`), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := Model(dir, ".")
	if err != nil || len(m.Tasks) != 1 || m.Tasks[0].Name != "sample" {
		t.Fatal(m, err)
	}
	run("run", m.Tasks[0].Name, "--")
}
