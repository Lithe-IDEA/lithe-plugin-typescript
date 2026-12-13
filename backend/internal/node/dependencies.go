package node

import (
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	workspacefs "github.com/Lithe-IDEA/lithe-plugin-typescript/internal/workspace"
)

// dependencies lists declared packages with the version Node would load, found
// the way Node resolves them: node_modules of the project, then of each parent
// folder up to the workspace root. A package that is not installed keeps its
// declared range.
func dependencies(workspace, instance string, pkg manifest) (out lithe.BuildDependencies) {
	installed, done := installedVersions(workspace, instance)
	defer done()
	for _, group := range []struct {
		scope string
		items map[string]string
	}{{"dependencies", pkg.Dependencies}, {"devDependencies", pkg.DevDependencies}, {"peerDependencies", pkg.PeerDependencies}, {"optionalDependencies", pkg.OptionalDependencies}} {
		for _, k := range keys(group.items) {
			d := lithe.BuildDependency{Name: k, Version: group.items[k], Scope: group.scope}
			if v := installed(k); v != "" {
				d.Version = v
				d.Properties = map[string]string{"declared": group.items[k]}
			}
			out.Dependencies = append(out.Dependencies, d)
		}
	}
	return
}

func installedVersions(workspace, instance string) (func(string) string, func()) {
	var roots []*os.Root
	for at := instance; ; at = path.Dir(at) {
		if dir, e := workspacefs.InstanceDir(workspace, at); e == nil {
			if root, e := os.OpenRoot(dir); e == nil {
				roots = append(roots, root)
			}
		}
		if at == "." {
			break
		}
	}
	return func(name string) string {
			if !fs.ValidPath(name) || strings.Contains(name, "\\") {
				return ""
			}
			for _, root := range roots {
				var meta struct{ Version string }
				if workspacefs.ReadDocument(root, "node_modules/"+name+"/package.json", &meta) == nil && meta.Version != "" {
					return meta.Version
				}
			}
			return ""
		}, func() {
			for _, root := range roots {
				root.Close()
			}
		}
}

func keys(items map[string]string) []string {
	names := make([]string, 0, len(items))
	for k := range items {
		names = append(names, k)
	}
	slices.Sort(names)
	return names
}
