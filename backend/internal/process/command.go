package process

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

func NewCapture(limit int) *capture { return &capture{limit: limit} }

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

func Run(ctx context.Context, dir string, env map[string]string, command string, args ...string) (lithe.BuildResult, error) {
	return RunCommand(ctx, dir, env, false, command, args...)
}

func RunCommand(ctx context.Context, dir string, env map[string]string, structured bool, command string, args ...string) (lithe.BuildResult, error) {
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
