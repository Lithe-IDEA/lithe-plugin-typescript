package node

import (
	"io/fs"
	"path/filepath"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

func Provider(ws *string) lithe.BuildProvider {
	return lithe.BuildProvider{
		Dependencies: func(r lithe.BuildRequest, c *lithe.Context) (lithe.BuildDependencies, error) {
			pkg, e := loadPackage(*ws, r.Root)
			return dependencies(pkg), e
		},
		PrepareRun: func(r lithe.BuildRunRequest, c *lithe.BuildContext) (lithe.BuildRunPlan, error) {
			if r.Target == nil || !runnable(r.Target.Name) {
				return lithe.BuildRunPlan{}, fs.ErrInvalid
			}
			return scriptPlan(*ws, r.Root, r.Target.Name, r.UserArguments)
		},
		Execute: func(r lithe.BuildExecuteRequest, c *lithe.BuildContext) (lithe.BuildResult, error) {
			if r.Task != "script" || r.ModelTask == nil {
				return lithe.BuildResult{}, fs.ErrInvalid
			}
			return executeScript(*ws, r.BuildOperation, r.ModelTask.Name, c)
		},
		DiscoverTests: func(r lithe.BuildRequest, c *lithe.Context) (out lithe.BuildDiscovery, e error) {
			p, e := loadPackage(*ws, r.Root)
			if e != nil {
				return out, e
			}
			dir := filepath.Join(*ws, r.Root)
			framework, ok := localRunner(dir, p)
			if ok {
				out.Tests, e = framework.list(c.Cancellation().Context(), dir, r.Environment)
				if e != nil {
					return out, e
				}
			}
			for _, k := range keys(p.Scripts) {
				if ok && k == "test" {
					continue
				}
				if testScript(k) {
					out.Tests = append(out.Tests, lithe.BuildTest{Suite: "Scripts", Case: k})
				}
			}
			return out, nil
		},
		Test: func(r lithe.BuildTestRequest, c *lithe.BuildContext) (lithe.BuildResult, error) {
			if r.Suite != "" && r.Suite != "Scripts" {
				p, e := loadPackage(*ws, r.Root)
				if e != nil {
					return lithe.BuildResult{}, e
				}
				dir := filepath.Join(*ws, r.Root)
				framework, ok := localRunner(dir, p)
				if !ok {
					return lithe.BuildResult{}, fs.ErrInvalid
				}
				return framework.run(c.Cancellation().Context(), dir, r.Environment, r.Suite, r.Case)
			}
			key := r.Case
			if key == "" {
				key = "test"
			}
			if !testScript(key) || (r.Suite != "" && r.Suite != "Scripts") {
				return lithe.BuildResult{}, fs.ErrInvalid
			}
			return executeScript(*ws, r.BuildOperation, key, c)
		},
	}
}
