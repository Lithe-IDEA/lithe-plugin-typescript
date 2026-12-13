package node

import (
	"os"
	"strings"

	workspacefs "github.com/Lithe-IDEA/lithe-plugin-typescript/internal/workspace"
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
	dir, e := workspacefs.InstanceDir(workspace, instance)
	if e != nil {
		return pkg, errInvalidRoot()
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return pkg, errInvalidRoot()
	}
	defer root.Close()
	return pkg, projectError(workspacefs.ReadDocument(root, "package.json", &pkg))
}
