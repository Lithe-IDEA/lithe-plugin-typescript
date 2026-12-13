package node

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Run with TEST_FRAMEWORKS=1 after installing the pinned test dependencies
// under dist/runner-fixture as documented in the README.
func TestFrameworks(t *testing.T) {
	if os.Getenv("TEST_FRAMEWORKS") != "1" {
		t.Skip("set TEST_FRAMEWORKS=1")
	}
	dir, e := filepath.Abs("../../../dist/runner-fixture")
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	for _, framework := range []string{"vitest", "jest"} {
		t.Run(framework, func(t *testing.T) {
			r, ok := localRunner(dir, manifest{Scripts: map[string]string{"test": framework}})
			if !ok {
				t.Fatal("missing framework")
			}
			file := filepath.Join(dir, "chosen.test.js")
			src := `describe('math',()=>{test('two + two',()=>{console.log('chosen-case-ran');expect(2+2).toBe(4)});test('not selected',()=>{throw Error('unwanted-case-ran')})})`
			if framework == "vitest" {
				src = "import {describe,test,expect} from 'vitest';\n" + src
			}
			f, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
			if e != nil {
				t.Fatal(e)
			}
			defer os.Remove(file)
			_, e = f.WriteString(src)
			if err := f.Close(); err != nil || e != nil {
				t.Fatal(e, err)
			}
			tests, e := r.list(ctx, dir, nil)
			if e != nil || len(tests) != 2 {
				t.Fatal(tests, e)
			}
			for _, tc := range tests {
				if tc.Suite != "chosen.test.js" {
					t.Fatal(tc)
				}
				res, e := r.run(ctx, nil, dir, nil, tc.Suite, tc.Case)
				if e != nil {
					t.Fatal(e)
				}
				if strings.HasSuffix(tc.Case, "two + two") {
					if res.ExitCode != 0 || !strings.Contains(res.Output, "chosen-case-ran") {
						t.Fatal(res)
					}
				} else if res.ExitCode == 0 || !strings.Contains(res.Output, "unwanted-case-ran") {
					t.Fatal(res)
				}
			}
		})
	}
}
