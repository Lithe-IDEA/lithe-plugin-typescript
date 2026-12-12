package main

import (
	"encoding/json"
	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxModelFile = 8 << 20

func readDocument(root *os.Root, name string, dst any) error {
	f, err := root.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxModelFile {
		return fs.ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(f, maxModelFile+1))
	if err != nil {
		return err
	}
	if len(data) > maxModelFile {
		return fs.ErrInvalid
	}
	return json.Unmarshal(data, dst)
}
func registerBuild(b *lithe.Backend) {
	var workspace string
	var zh bool
	b.OnInitialize(func(i *lithe.Initialize) error {
		workspace, _ = i.RootPath()
		locale, _ := i.Locale()
		zh = strings.HasPrefix(locale, "zh")
		return nil
	})
	p := features(&workspace)
	p.Model = func(r lithe.BuildRequest, c *lithe.Context) (lithe.BuildModel, error) {
		if err := c.CheckCancelled(); err != nil {
			return lithe.BuildModel{}, err
		}
		m, err := projectModel(workspace, r.Root)
		if err != nil {
			message := "Check project files and refresh the build model."
			if zh {
				message = "请检查项目文件并刷新构建模型。"
			}
			return lithe.BuildModel{}, lithe.NewPluginError("model.invalidProject", message)
		}
		return m, c.CheckCancelled()
	}
	if err := b.Build(p); err != nil {
		os.Exit(1)
	}
}
func projectModel(workspace, instance string) (lithe.BuildModel, error) {
	var m lithe.BuildModel
	if !filepath.IsAbs(workspace) || !fs.ValidPath(instance) || strings.Contains(instance, "\\") {
		return m, fs.ErrInvalid
	}
	ws, err := os.OpenRoot(workspace)
	if err != nil {
		return m, err
	}
	defer ws.Close()
	root, err := ws.OpenRoot(filepath.FromSlash(instance))
	if err != nil {
		return m, err
	}
	defer root.Close()
	name := filepath.Base(filepath.Join(workspace, instance))
	var names []string
	var pkg struct {
		Name    string
		Scripts map[string]string
	}
	if err = readDocument(root, "package.json", &pkg); err != nil {
		return m, err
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
