package provider

import (
	"path/filepath"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/node"
)

func Register(b *lithe.Backend) error {
	var workspace string
	p := node.Provider(&workspace)
	p.Model = func(r lithe.BuildRequest, c *lithe.Context) (lithe.BuildModel, error) {
		if err := c.CheckCancelled(); err != nil {
			return lithe.BuildModel{}, err
		}
		m, err := node.Model(workspace, r.Root)
		if err != nil {
			return lithe.BuildModel{}, err
		}
		return m, c.CheckCancelled()
	}
	b.OnInitialize(func(i *lithe.Initialize) error {
		root, ok := i.RootPath()
		if !ok || !filepath.IsAbs(root) {
			return msg.Error("workspace.invalidRoot", "Expected an absolute workspace root.", "工作区根目录必须是绝对路径。")
		}
		workspace = root
		return nil
	})
	for _, method := range []string{"lithe/build/model", "lithe/build/dependencies", "lithe/build/discoverTests"} {
		if err := b.SuppressSuccessDiagnostics(method); err != nil {
			return err
		}
	}
	return b.Build(p)
}
