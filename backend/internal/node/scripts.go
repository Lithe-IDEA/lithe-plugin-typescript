package node

import (
	"path/filepath"
	"strings"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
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

func executeScript(ws string, r lithe.BuildOperation, key string, c *lithe.BuildContext) (lithe.BuildResult, error) {
	plan, e := scriptPlan(ws, r.Root, key, r.UserArguments)
	if e != nil {
		return lithe.BuildResult{}, e
	}
	dir := filepath.Join(ws, r.Root)
	return process.Stream(c.Cancellation().Context(), process.Reporter(c), dir, r.Environment, plan.Executable.Value, plan.Arguments...)
}
