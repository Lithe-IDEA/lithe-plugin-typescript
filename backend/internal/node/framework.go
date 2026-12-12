package node

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/process"
	workspacefs "github.com/Lithe-IDEA/lithe-plugin-typescript/internal/workspace"
)

// Only take over plain, project-local test commands. Do not guess how to
// reproduce wrapper scripts, custom config flags or unsupported CLI versions.
type runner struct {
	file string
	jest bool
}

func localRunner(dir string, p manifest) (runner, bool) {
	var r runner
	switch strings.TrimSpace(p.Scripts["test"]) {
	case "vitest", "vitest run":
		r.file = "node_modules/vitest/vitest.mjs"
	case "jest":
		r = runner{"node_modules/jest/bin/jest.js", true}
	default:
		return r, false
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return r, false
	}
	defer root.Close()
	if info, e := root.Stat(r.file); e != nil || !info.Mode().IsRegular() {
		return r, false
	}
	var meta struct{ Version string }
	name := "vitest"
	if r.jest {
		name = "jest"
	}
	if workspacefs.ReadDocument(root, "node_modules/"+name+"/package.json", &meta) != nil {
		return r, false
	}
	if r.jest {
		return r, strings.HasPrefix(meta.Version, "30.5.")
	}
	return r, strings.HasPrefix(meta.Version, "5.")
}

func (r runner) list(ctx context.Context, dir string, env map[string]string) (out []lithe.BuildTest, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	args := []string{r.file, "list", "--json"}
	if r.jest {
		args = []string{r.file, "--collectTests", "--json", "--runInBand"}
	}
	result, e := process.RunCommand(ctx, dir, env, true, "node", args...)
	if e != nil {
		return nil, e
	}
	invalid := lithe.NewPluginError("test.discoveryFailed", "Test discovery failed / 测试发现失败")
	if result.ExitCode != 0 {
		return nil, invalid
	}
	add := func(file, name string) error {
		rel, e := filepath.Rel(dir, file)
		if e != nil || !filepath.IsLocal(rel) || name == "" || len(out) >= 10000 {
			return invalid
		}
		out = append(out, lithe.BuildTest{Suite: filepath.ToSlash(rel), Case: name})
		return nil
	}
	if r.jest {
		var doc struct {
			TestResults []struct {
				Name             string
				AssertionResults []struct{ FullName string }
			}
		}
		if json.Unmarshal([]byte(result.Output), &doc) != nil || doc.TestResults == nil {
			return nil, invalid
		}
		for _, file := range doc.TestResults {
			for _, a := range file.AssertionResults {
				if e := add(file.Name, a.FullName); e != nil {
					return nil, e
				}
			}
		}
	} else {
		var rows []struct{ File, Name string }
		if json.Unmarshal([]byte(result.Output), &rows) != nil || rows == nil {
			return nil, invalid
		}
		for _, row := range rows {
			if e := add(row.File, row.Name); e != nil {
				return nil, e
			}
		}
	}
	return out, nil
}

func (r runner) run(ctx context.Context, dir string, env map[string]string, suite, name string) (lithe.BuildResult, error) {
	if !fs.ValidPath(suite) || !filepath.IsLocal(suite) || strings.Contains(suite, "\\") || suite == "." {
		return lithe.BuildResult{}, fs.ErrInvalid
	}
	file := filepath.Join(dir, suite)
	args := []string{r.file, "run", file}
	if r.jest {
		args = []string{r.file, "--runInBand", "--runTestsByPath", file}
	}
	if name != "" {
		args = append(args, "--testNamePattern", "^"+regexp.QuoteMeta(name)+"$")
	}
	return process.Run(ctx, dir, env, "node", args...)
}
