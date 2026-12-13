package node

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/process"
)

func scriptPlan(workspace, instance, key string, user []string) (lithe.BuildRunPlan, error) {
	var plan lithe.BuildRunPlan
	p, e := loadPackage(workspace, instance)
	if e != nil {
		return plan, e
	}
	if _, ok := p.Scripts[key]; !ok || key == "" || strings.HasPrefix(key, "-") || strings.ContainsAny(key, "\r\n\x00") {
		return plan, errUnknownScript()
	}
	pm, e := manager(workspace, instance)
	if e != nil {
		return plan, e
	}
	args := []string{"run", key}
	if pm == "npm" && len(user) > 0 {
		args = append(args, "--")
	}
	return lithe.BuildRunPlan{Executable: lithe.BuildExecutable{Kind: "command", Value: pm}, WorkingDirectory: instance, Arguments: append(args, user...), Environment: map[string]string{}}, nil
}

// Run the official npm.cmd payload directly. cmd.exe would parse script names
// and user arguments as shell syntax. Desktop-owned run plans stay portable.
func windowsNpm(shim string, args []string) ([]string, error) {
	cli := filepath.Join(filepath.Dir(shim), "node_modules", "npm", "bin", "npm-cli.js")
	if info, err := os.Stat(cli); err != nil || !info.Mode().IsRegular() {
		return nil, msg.Error("tool.npmLayout", "Use a Node.js installation with npm-cli.js alongside npm.cmd.", "请使用同时提供 npm.cmd 和 npm-cli.js 的 Node.js 安装包。")
	}
	return append([]string{cli}, args...), nil
}

func executeScript(ws string, r lithe.BuildOperation, key string, c *lithe.BuildContext) (lithe.BuildResult, error) {
	plan, e := scriptPlan(ws, r.Root, key, r.UserArguments)
	if e != nil {
		return lithe.BuildResult{}, e
	}
	if runtime.GOOS == "windows" && plan.Executable.Value == "npm" {
		shim, err := exec.LookPath("npm")
		if err != nil {
			return lithe.BuildResult{}, msg.Error("tool.notFound", "Install Node.js with npm and refresh the project.", "请安装含 npm 的 Node.js 并刷新项目。")
		}
		if strings.EqualFold(filepath.Ext(shim), ".cmd") {
			plan.Arguments, err = windowsNpm(shim, plan.Arguments)
			if err != nil {
				return lithe.BuildResult{}, err
			}
			plan.Executable.Value = "node"
		}
	}
	dir := filepath.Join(ws, r.Root)
	return process.Stream(c.Cancellation().Context(), process.Reporter(c), dir, r.Environment, plan.Executable.Value, plan.Arguments...)
}
