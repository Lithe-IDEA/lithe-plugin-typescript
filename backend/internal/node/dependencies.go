package node

import (
	"slices"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

func dependencies(pkg manifest) (out lithe.BuildDependencies) {
	for _, group := range []struct {
		scope string
		items map[string]string
	}{{"dependencies", pkg.Dependencies}, {"devDependencies", pkg.DevDependencies}, {"peerDependencies", pkg.PeerDependencies}, {"optionalDependencies", pkg.OptionalDependencies}} {
		for _, k := range keys(group.items) {
			out.Dependencies = append(out.Dependencies, lithe.BuildDependency{Name: k, Version: group.items[k], Scope: group.scope})
		}
	}
	return
}

func keys(items map[string]string) []string {
	names := make([]string, 0, len(items))
	for k := range items {
		names = append(names, k)
	}
	slices.Sort(names)
	return names
}
