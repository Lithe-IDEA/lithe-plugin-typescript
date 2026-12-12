package provider

import (
	"path/filepath"
	"strings"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/node"
)

func Register(b *lithe.Backend) error {
	var workspace string
	var zh bool
	p := node.Provider(&workspace)
	p.Model = func(r lithe.BuildRequest, c *lithe.Context) (lithe.BuildModel, error) {
		if err := c.CheckCancelled(); err != nil {
			return lithe.BuildModel{}, err
		}
		m, err := node.Model(workspace, r.Root)
		if err != nil {
			message := "Check project files and refresh the build model."
			if zh {
				message = "请检查项目文件并刷新构建模型。"
			}
			return lithe.BuildModel{}, lithe.NewPluginError("model.invalidProject", message)
		}
		return m, c.CheckCancelled()
	}
	b.OnInitialize(func(i *lithe.Initialize) error {
		root, ok := i.RootPath()
		if !ok || !filepath.IsAbs(root) {
			return lithe.NewPluginError("workspace.invalidRoot", "Expected an absolute workspace root.")
		}
		workspace = root
		locale, _ := i.Locale()
		zh = strings.HasPrefix(locale, "zh")
		return nil
	})
	return b.Build(p)
}
