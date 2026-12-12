package main

import (
	"context"
	"errors"
	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Instance roots are workspace relative. Resolve through os.Root before handing
// the directory to a user-initiated tool (never invoke a shell).
func instanceDir(workspace, instance string) (string, error) {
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

type capture struct {
	strings.Builder
	limit    int
	overflow bool
}

func (o *capture) Write(p []byte) (int, error) {
	n := len(p)
	if n > o.limit-o.Len() {
		p = p[:o.limit-o.Len()]
		o.overflow = true
	}
	o.Builder.Write(p)
	return n, nil
}
func tool(ctx context.Context, dir string, env map[string]string, command string, args ...string) (lithe.BuildResult, error) {
	return runCommand(ctx, dir, env, false, command, args...)
}
func runCommand(ctx context.Context, dir string, env map[string]string, structured bool, command string, args ...string) (lithe.BuildResult, error) {
	var out capture
	out.limit = 1 << 20
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = dir
	cmd.Stdout = &out
	if !structured {
		cmd.Stderr = &out
	} else {
		out.limit = 8 << 20
	}
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = cmd.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	err := cmd.Run()
	if ctx.Err() != nil {
		return lithe.BuildResult{}, ctx.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return lithe.BuildResult{}, err
	}
	text := strings.ToValidUTF8(out.String(), "�")
	if out.overflow {
		text += "\n…"
	}
	return lithe.BuildResult{ExitCode: int32(cmd.ProcessState.ExitCode()), Output: text}, nil
}
