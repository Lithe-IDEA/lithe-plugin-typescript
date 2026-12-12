package language

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/process"
)

// Direct stdio smoke test, independent of the desktop's private state.
func TestCompletion(t *testing.T) {
	server := os.Getenv("LSP_BIN")
	if server == "" {
		t.Skip("set LSP_BIN to run integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	plan, err := Resolve([]byte(`{"serverID":"typescript"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, server, plan.(map[string]any)["arguments"].([]string)...)
	cmd.Dir = t.TempDir()
	cmd.WaitDelay = time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	diagnostic := process.NewCapture(2048)
	cmd.Stderr = diagnostic
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		in.Close()
		if t.Failed() {
			cancel()
		}
		if e := cmd.Wait(); e != nil {
			t.Errorf("server exit: %v; stderr: %s", e, diagnostic.String())
		}
	}()
	r := bufio.NewReader(out)
	send := func(b any) {
		data, e := json.Marshal(b)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = fmt.Fprintf(in, "Content-Length: %d\r\n\r\n%s", len(data), data); e != nil {
			t.Fatal(e)
		}
	}
	receive := func(id int) string {
		for {
			size := 0
			for {
				line, e := r.ReadString('\n')
				if e != nil {
					t.Fatal(e)
				}
				if line == "\r\n" {
					break
				}
				if strings.HasPrefix(line, "Content-Length:") {
					fmt.Sscanf(line, "Content-Length: %d", &size)
				}
			}
			if size < 1 || size > 8<<20 {
				t.Fatal(size)
			}
			body := make([]byte, size)
			if _, e := io.ReadFull(r, body); e != nil {
				t.Fatal(e)
			}
			var msg struct {
				ID            any
				Method        string
				Error, Result json.RawMessage
			}
			if e := json.Unmarshal(body, &msg); e != nil {
				t.Fatal(e)
			}
			if msg.Method != "" {
				if msg.ID != nil {
					send(map[string]any{"jsonrpc": "2.0", "id": msg.ID, "result": nil})
				}
				continue
			}
			if msg.ID == float64(id) {
				if len(msg.Error) > 0 {
					t.Fatal(string(msg.Error))
				}
				return string(msg.Result)
			}
		}
	}
	root := (&url.URL{Scheme: "file", Path: filepath.ToSlash(cmd.Dir)}).String()
	uri := root + "/sample.ts"
	send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"processId": os.Getpid(), "rootUri": root, "capabilities": map[string]any{}}})
	if !strings.Contains(receive(1), "completionProvider") {
		t.Fatal("no completion")
	}
	send(map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}})
	text := "const item = { litheMember: 42 };\nitem."
	send(map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{"textDocument": map[string]any{"uri": uri, "version": 1, "languageId": "typescript", "text": text}}})
	send(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "textDocument/completion", "params": map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]int{"line": 1, "character": 5}}})
	if !strings.Contains(receive(2), "litheMember") {
		t.Fatal("member missing")
	}
	send(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "shutdown"})
	receive(3)
	send(map[string]any{"jsonrpc": "2.0", "method": "exit"})
}
