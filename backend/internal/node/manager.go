package node

import (
	"os"
	"path"
	"strings"

	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/msg"
	workspacefs "github.com/Lithe-IDEA/lithe-plugin-typescript/internal/workspace"
)

// Prefer an explicit declaration over any lockfile. Never silently replace
// an unsupported or ambiguous manager with npm.
func manager(workspace, instance string) (string, error) {
	selected := ""
	for at := instance; ; at = path.Dir(at) {
		dir, e := workspacefs.InstanceDir(workspace, at)
		if e != nil {
			return "", errInvalidRoot()
		}
		root, e := os.OpenRoot(dir)
		if e != nil {
			return "", errInvalidRoot()
		}
		var p struct{ PackageManager string }
		e = workspacefs.ReadDocument(root, "package.json", &p)
		if e != nil && !os.IsNotExist(e) {
			root.Close()
			return "", projectError(e)
		}
		if p.PackageManager != "" {
			root.Close()
			name, _, _ := strings.Cut(p.PackageManager, "@")
			switch name {
			case "npm", "pnpm", "yarn", "bun":
				return name, nil
			}
			return "", msg.Error("package.unsupportedManager", "Use npm, pnpm, Yarn or Bun in packageManager.", "packageManager 请使用 npm、pnpm、Yarn 或 Bun。")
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
		return "", msg.Error("package.conflictingLocks", "Multiple lockfiles found. Set packageManager in package.json.", "发现多个锁文件，请在 package.json 中设置 packageManager。")
	}
	if selected == "" {
		selected = "npm"
	}
	return selected, nil
}
