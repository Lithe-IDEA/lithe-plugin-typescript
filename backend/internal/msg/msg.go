// Package msg builds the coded, localized errors the backend returns to Lithe.
// Messages never carry paths: the host log keeps only the code, and the user
// sees the message.
package msg

import (
	"strings"
	"sync/atomic"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

var chinese atomic.Bool

// Register reads the host locale at initialize.
func Register(b *lithe.Backend) {
	b.OnInitialize(func(i *lithe.Initialize) error {
		locale, _ := i.Locale()
		chinese.Store(strings.HasPrefix(locale, "zh"))
		return nil
	})
}

// Text picks the message for the host locale.
func Text(en, zh string) string {
	if chinese.Load() {
		return zh
	}
	return en
}

// Error is a plugin error whose message follows the host locale.
func Error(code, en, zh string) *lithe.PluginError {
	return lithe.NewPluginError(code, Text(en, zh))
}
