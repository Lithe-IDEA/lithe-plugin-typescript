package language

import (
	"encoding/json"
	"runtime"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

// The host owns process lifetime and workspace trust. Never run a project binary here.
func Resolve(raw json.RawMessage, _ *lithe.Context) (any, error) {
	var req struct {
		ServerID string
		Settings struct{ SingleThreaded bool }
	}
	if json.Unmarshal(raw, &req) != nil {
		return nil, lithe.NewPluginError("launch.invalidRequest", "Invalid launch request / 启动参数无效")
	}
	switch req.ServerID {
	case "typescript", "typescriptreact", "javascript", "javascriptreact":
	default:
		return nil, lithe.NewPluginError("launch.unknownLanguage", "Unknown language / 未知语言")
	}
	path := "server/tsc"
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	env := map[string]string{}
	if req.Settings.SingleThreaded {
		env["GOMAXPROCS"] = "1"
	}
	return map[string]any{"executable": map[string]string{"kind": "packaged", "path": path}, "arguments": []string{"--lsp", "--stdio"}, "environment": env}, nil
}
