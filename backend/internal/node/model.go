package node

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	workspacefs "github.com/Lithe-IDEA/lithe-plugin-typescript/internal/workspace"
)

// Model lists package.json scripts; failures are coded plugin errors.
func Model(workspace, instance string) (lithe.BuildModel, error) {
	var m lithe.BuildModel
	if !filepath.IsAbs(workspace) || !fs.ValidPath(instance) || strings.Contains(instance, "\\") {
		return m, errInvalidRoot()
	}
	ws, err := os.OpenRoot(workspace)
	if err != nil {
		return m, errInvalidRoot()
	}
	defer ws.Close()
	root, err := ws.OpenRoot(filepath.FromSlash(instance))
	if err != nil {
		return m, errInvalidRoot()
	}
	defer root.Close()
	name := filepath.Base(filepath.Join(workspace, instance))
	var names []string
	var pkg struct {
		Name    string
		Scripts map[string]string
	}
	if err = workspacefs.ReadDocument(root, "package.json", &pkg); err != nil {
		return m, projectError(err)
	}
	if pkg.Name != "" {
		name = pkg.Name
	}
	for script := range pkg.Scripts {
		names = append(names, script)
	}
	m.Projects = []lithe.BuildProject{{Name: name, Path: "."}}
	sort.Strings(names)
	for i, key := range names {
		if key == "" || strings.HasPrefix(key, "-") || strings.ContainsAny(key, "\r\n\x00") || i > 0 && names[i-1] == key {
			continue
		}
		if runnable(key) {
			m.Targets = append(m.Targets, lithe.BuildTarget{Name: key, Path: ".", Tags: []string{"application"}})
		}
		m.Tasks = append(m.Tasks, lithe.BuildTask{Name: key, Template: "script", Path: "."})
	}
	return m, nil
}
