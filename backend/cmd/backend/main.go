package main

import (
	"fmt"
	"os"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/language"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-typescript/internal/provider"
)

// version is set from plugin.json by build.sh.
var version = "dev"

func main() {
	backend := lithe.NewBackend("typescript-support").Version(version)
	msg.Register(backend)
	var err error
	if len(os.Args) == 2 && os.Args[1] == "--build" {
		err = provider.Register(backend)
	} else {
		err = backend.Function("launch.resolve", language.Resolve)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "register backend: %v\n", err)
		os.Exit(1)
	}
	os.Exit(backend.Listen())
}
