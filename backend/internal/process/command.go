package process

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/msg"
)

// chunkLimit keeps each streamed chunk well inside one progress notification.
const chunkLimit = 32 << 10

// NewCapture returns a writer that keeps the first limit bytes written to it.
func NewCapture(limit int) *capture { return &capture{limit: limit} }

type capture struct {
	strings.Builder
	limit    int
	overflow bool
	stream   func(string)
	pending  []byte
}

// Write keeps the first limit bytes for the final result and streams every
// byte. exec calls it from one goroutine because stdout and stderr share it.
func (o *capture) Write(p []byte) (int, error) {
	n := len(p)
	if o.stream != nil {
		o.forward(p)
	}
	if n > o.limit-o.Len() {
		p = p[:o.limit-o.Len()]
		o.overflow = true
	}
	o.Builder.Write(p)
	return n, nil
}

// forward streams complete runes only, holding back a rune split across writes.
func (o *capture) forward(p []byte) {
	buf := append(o.pending, p...)
	for len(buf) > chunkLimit {
		cut := chunkLimit
		for i := 0; i < utf8.UTFMax && !utf8.RuneStart(buf[cut]); i++ {
			cut--
		}
		o.stream(strings.ToValidUTF8(string(buf[:cut]), "�"))
		buf = buf[cut:]
	}
	keep := len(buf)
	for i := len(buf) - 1; i >= 0 && i >= len(buf)-utf8.UTFMax; i-- {
		if utf8.RuneStart(buf[i]) {
			if !utf8.FullRune(buf[i:]) {
				keep = i
			}
			break
		}
	}
	if keep > 0 {
		o.stream(strings.ToValidUTF8(string(buf[:keep]), "�"))
	}
	o.pending = append([]byte(nil), buf[keep:]...)
}

func (o *capture) flush() {
	if o.stream != nil && len(o.pending) > 0 {
		o.stream(strings.ToValidUTF8(string(o.pending), "�"))
		o.pending = nil
	}
}

// Run runs command and returns its combined output, at most 1 MiB.
func Run(ctx context.Context, dir string, env map[string]string, command string, args ...string) (lithe.BuildResult, error) {
	return run(ctx, dir, env, nil, false, command, args...)
}

// RunCommand with structured set keeps only stdout, up to 8 MiB, for tools
// that print a JSON document there.
func RunCommand(ctx context.Context, dir string, env map[string]string, structured bool, command string, args ...string) (lithe.BuildResult, error) {
	return run(ctx, dir, env, nil, structured, command, args...)
}

// Stream is Run that also passes output to stream as it arrives; nil streams
// nothing. The result still holds the whole bounded output, as the contract
// requires.
func Stream(ctx context.Context, stream func(string), dir string, env map[string]string, command string, args ...string) (lithe.BuildResult, error) {
	return run(ctx, dir, env, stream, false, command, args...)
}

// Reporter streams text to the build window of c.
func Reporter(c *lithe.BuildContext) func(string) {
	return func(text string) { c.Report("", text, nil) }
}

func run(ctx context.Context, dir string, env map[string]string, stream func(string), structured bool, command string, args ...string) (lithe.BuildResult, error) {
	out := capture{limit: 1 << 20, stream: stream}
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = dir
	cmd.Stdout = &out
	if structured {
		out.limit = 8 << 20
	} else {
		cmd.Stderr = &out
	}
	cmd.WaitDelay = 2 * time.Second
	isolate(cmd)
	cmd.Env = cmd.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	err := cmd.Run()
	out.flush()
	if ctx.Err() != nil {
		return lithe.BuildResult{}, lithe.ErrCancelled
	}
	if errors.Is(err, exec.ErrNotFound) {
		return lithe.BuildResult{}, msg.Error("tool.notFound", command+" was not found. Install it or set it in Settings.", "找不到 "+command+"，请安装或在设置中指定。")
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
