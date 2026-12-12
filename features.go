package main

import (
	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type manifest struct {
	PackageManager                                                                 string
	Scripts, Dependencies, DevDependencies, PeerDependencies, OptionalDependencies map[string]string
}

func runnable(key string) bool {
	prefix, _, _ := strings.Cut(key, ":")
	switch prefix {
	case "dev", "start", "serve", "preview":
		return true
	}
	return false
}
func testScript(key string) bool { return key == "test" || strings.HasPrefix(key, "test:") }
func loadPackage(workspace, instance string) (manifest, error) {
	var pkg manifest
	dir, e := instanceDir(workspace, instance)
	if e != nil {
		return pkg, e
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return pkg, e
	}
	defer root.Close()
	return pkg, readDocument(root, "package.json", &pkg)
}

// Prefer an explicit declaration over any lockfile. Never silently replace
// an unsupported or ambiguous manager with npm.
func manager(workspace, instance string) (string, error) {
	selected := ""
	for at := instance; ; at = path.Dir(at) {
		dir, e := instanceDir(workspace, at)
		if e != nil {
			return "", e
		}
		root, e := os.OpenRoot(dir)
		if e != nil {
			return "", e
		}
		var p struct{ PackageManager string }
		e = readDocument(root, "package.json", &p)
		if e != nil && !os.IsNotExist(e) {
			root.Close()
			return "", e
		}
		if p.PackageManager != "" {
			root.Close()
			name, _, _ := strings.Cut(p.PackageManager, "@")
			switch name {
			case "npm", "pnpm", "yarn", "bun":
				return name, nil
			}
			return "", lithe.NewPluginError("package.unsupportedManager", "Use npm, pnpm, Yarn or Bun in packageManager.")
		}
		if selected == "" {
			for filename, pm := range map[string]string{"package-lock.json": "npm", "npm-shrinkwrap.json": "npm", "yarn.lock": "yarn", "pnpm-lock.yaml": "pnpm", "pnpm-workspace.yaml": "pnpm", "bun.lock": "bun", "bun.lockb": "bun"} {
				if info, e := root.Stat(filename); e == nil && info.Mode().IsRegular() {
					if selected != "" && selected != pm {
						selected = "conflict"
						break
					}
					selected = pm
				}
			}
		}
		root.Close()
		if at == "." {
			break
		}
	}
	if selected == "conflict" {
		return "", lithe.NewPluginError("package.conflictingLocks", "Multiple lockfiles found. Set packageManager in package.json.")
	}
	if selected == "" {
		selected = "npm"
	}
	return selected, nil
}
func scriptPlan(workspace, instance, key string, user []string) (lithe.BuildRunPlan, error) {
	var plan lithe.BuildRunPlan
	p, e := loadPackage(workspace, instance)
	if e != nil {
		return plan, e
	}
	if _, ok := p.Scripts[key]; !ok || key == "" || strings.HasPrefix(key, "-") || strings.ContainsAny(key, "\r\n\x00") {
		return plan, fs.ErrInvalid
	}
	pm, e := manager(workspace, instance)
	if e != nil {
		return plan, e
	}
	args := []string{"run", key}
	if pm == "npm" && len(user) > 0 {
		args = append(args, "--")
	}
	return lithe.BuildRunPlan{Executable: lithe.BuildExecutable{Kind: "command", Value: pm}, WorkingDirectory: instance, Arguments: append(args, user...), Environment: map[string]string{}}, nil
}
func executeScript(ws string, r lithe.BuildOperation, key string, c *lithe.BuildContext) (lithe.BuildResult, error) {
	plan, e := scriptPlan(ws, r.Root, key, r.UserArguments)
	if e != nil {
		return lithe.BuildResult{}, e
	}
	dir := filepath.Join(ws, r.Root)
	return tool(c.Cancellation().Context(), dir, r.Environment, plan.Executable.Value, plan.Arguments...)
}
func dependencies(pkg manifest) (out lithe.BuildDependencies) {
	for _, group := range []struct {
		scope string
		items map[string]string
	}{{"dependencies", pkg.Dependencies}, {"devDependencies", pkg.DevDependencies}, {"peerDependencies", pkg.PeerDependencies}, {"optionalDependencies", pkg.OptionalDependencies}} {
		for _, k := range keys(group.items) {
			out.Dependencies = append(out.Dependencies, lithe.BuildDependency{Name: k, Version: group.items[k], Scope: group.scope})
		}
	}
	return
}
func keys(items map[string]string) []string {
	names := make([]string, 0, len(items))
	for k := range items {
		names = append(names, k)
	}
	slices.Sort(names)
	return names
}
func features(ws *string) lithe.BuildProvider {
	return lithe.BuildProvider{
		Dependencies: func(r lithe.BuildRequest, c *lithe.Context) (lithe.BuildDependencies, error) {
			pkg, e := loadPackage(*ws, r.Root)
			return dependencies(pkg), e
		},
		PrepareRun: func(r lithe.BuildRunRequest, c *lithe.BuildContext) (lithe.BuildRunPlan, error) {
			if r.Target == nil || !runnable(r.Target.Name) {
				return lithe.BuildRunPlan{}, fs.ErrInvalid
			}
			return scriptPlan(*ws, r.Root, r.Target.Name, r.UserArguments)
		},
		Execute: func(r lithe.BuildExecuteRequest, c *lithe.BuildContext) (lithe.BuildResult, error) {
			if r.Task != "script" || r.ModelTask == nil {
				return lithe.BuildResult{}, fs.ErrInvalid
			}
			return executeScript(*ws, r.BuildOperation, r.ModelTask.Name, c)
		},
		DiscoverTests: func(r lithe.BuildRequest, c *lithe.Context) (out lithe.BuildDiscovery, e error) {
			p, e := loadPackage(*ws, r.Root)
			if e != nil {
				return out, e
			}
			dir := filepath.Join(*ws, r.Root)
			framework, ok := localRunner(dir, p)
			if ok {
				out.Tests, e = framework.list(c.Cancellation().Context(), dir, r.Environment)
				if e != nil {
					return out, e
				}
			}
			for _, k := range keys(p.Scripts) {
				if ok && k == "test" {
					continue
				}
				if testScript(k) {
					out.Tests = append(out.Tests, lithe.BuildTest{Suite: "Scripts", Case: k})
				}
			}
			return out, nil
		},
		Test: func(r lithe.BuildTestRequest, c *lithe.BuildContext) (lithe.BuildResult, error) {
			if r.Suite != "" && r.Suite != "Scripts" {
				p, e := loadPackage(*ws, r.Root)
				if e != nil {
					return lithe.BuildResult{}, e
				}
				dir := filepath.Join(*ws, r.Root)
				framework, ok := localRunner(dir, p)
				if !ok {
					return lithe.BuildResult{}, fs.ErrInvalid
				}
				return framework.run(c.Cancellation().Context(), dir, r.Environment, r.Suite, r.Case)
			}
			key := r.Case
			if key == "" {
				key = "test"
			}
			if !testScript(key) || (r.Suite != "" && r.Suite != "Scripts") {
				return lithe.BuildResult{}, fs.ErrInvalid
			}
			return executeScript(*ws, r.BuildOperation, key, c)
		},
	}
}
