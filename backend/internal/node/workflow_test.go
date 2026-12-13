package node

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/process"
)

func TestScriptFeatures(t *testing.T) {
	ws := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		f := filepath.Join(ws, name)
		if err := os.MkdirAll(filepath.Dir(f), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("app/package.json", `{"name":"web","scripts":{"test:unit":"node --test","dev":"vite","lint":"eslint","start":"node main.js"},"dependencies":{"react":"^19"},"devDependencies":{"vite":"*"}}`)
	m, e := Model(ws, "app")
	if e != nil || len(m.Targets) != 2 || m.Targets[0].Name != "dev" || m.Targets[1].Name != "start" {
		t.Fatal(m, e)
	}
	f := Provider(&ws)
	r := lithe.BuildRequest{Root: "app"}
	deps, e := f.Dependencies(r, nil)
	if e != nil || len(deps.Dependencies) != 2 || deps.Dependencies[0].Name != "react" || deps.Dependencies[0].Version != "^19" {
		t.Fatal(deps, e)
	}
	write("node_modules/react/package.json", `{"version":"19.2.1"}`)
	deps, e = f.Dependencies(r, nil)
	if react := deps.Dependencies[0]; e != nil || react.Version != "19.2.1" || react.Properties["declared"] != "^19" || deps.Dependencies[1].Version != "*" {
		t.Fatal(deps, e)
	}
	tests, e := f.DiscoverTests(r, nil)
	if e != nil || len(tests.Tests) != 1 || tests.Tests[0].Case != "test:unit" {
		t.Fatal(tests, e)
	}
	write("pnpm-lock.yaml", "")
	if pm, e := manager(ws, "app"); e != nil || pm != "pnpm" {
		t.Fatal(pm, e)
	}
	write("yarn.lock", "")
	if _, e := manager(ws, "app"); e == nil {
		t.Fatal("conflicting lockfiles")
	}
	for _, pm := range []string{"npm", "pnpm", "bun", "yarn"} {
		write("package.json", `{"packageManager":"`+pm+`@1.0.0"}`)
		plan, e := scriptPlan(ws, "app", "dev", []string{"a b"})
		args := []string{"run", "dev"}
		if pm == "npm" {
			args = append(args, "--")
		}
		if e != nil || plan.Executable.Value != pm || plan.WorkingDirectory != "app" || !slices.Equal(plan.Arguments, append(args, "a b")) {
			t.Fatal(plan, e)
		}
	}
	if _, err := scriptPlan(ws, "app", "unknown", nil); err == nil {
		t.Fatal("accepted stale script")
	}
}

func TestStarters(t *testing.T) {
	if os.Getenv("TEST_TOOL") == "" {
		t.Skip("set TEST_TOOL=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, lang := range []string{"typescript", "javascript"} {
		dir, e := filepath.Abs("../../../templates/" + lang)
		if e != nil {
			t.Fatal(e)
		}
		plan, e := scriptPlan(dir, ".", "start", nil)
		if e != nil {
			t.Fatal(e)
		}
		result, e := process.Run(ctx, dir, nil, plan.Executable.Value, plan.Arguments...)
		if e != nil || result.ExitCode != 0 {
			t.Fatal(result, e)
		}
	}
}
