package workspace

import (
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Instance roots are workspace relative. Resolve through os.Root before handing
// the directory to a user-initiated tool (never invoke a shell).
func InstanceDir(workspace, instance string) (string, error) {
	if !filepath.IsAbs(workspace) || !fs.ValidPath(instance) || strings.Contains(instance, "\\") {
		return "", fs.ErrInvalid
	}
	ws, err := os.OpenRoot(workspace)
	if err != nil {
		return "", err
	}
	defer ws.Close()
	dir, err := ws.OpenRoot(filepath.FromSlash(instance))
	if err != nil {
		return "", err
	}
	defer dir.Close()
	return dir.Name(), nil
}

const maxModelFile = 8 << 20

func ReadDocument(root *os.Root, name string, dst any) error {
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
