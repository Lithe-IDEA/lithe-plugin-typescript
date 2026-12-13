package node

import (
	"errors"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/msg"
)

// projectError keeps coded errors and reports any other failure to read the
// project as one code, without the paths the underlying error holds.
func projectError(err error) error {
	var coded *lithe.PluginError
	if err == nil || errors.As(err, &coded) || errors.Is(err, lithe.ErrCancelled) {
		return err
	}
	return msg.Error("package.unreadable", "package.json cannot be read. Check that it exists and is valid JSON.", "无法读取 package.json，请确认文件存在且是有效的 JSON。")
}

func errUnknownScript() error {
	return msg.Error("script.unknown", "This script is not in package.json. Refresh the project.", "package.json 中没有这个脚本，请刷新项目。")
}

func errUnknownTest() error {
	return msg.Error("test.unknownSuite", "This test is no longer available. Refresh the test list.", "这个测试已不存在，请刷新测试列表。")
}

func errInvalidRoot() error {
	return msg.Error("project.invalidRoot", "The project folder cannot be opened. Refresh the project list.", "无法打开项目目录，请刷新项目列表。")
}
