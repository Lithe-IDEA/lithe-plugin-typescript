package language

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	data, err := os.ReadFile("../../../plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Languages []struct {
			ID      string
			Grammar struct{ Path string }
		}
	}
	if err = json.Unmarshal(data, &manifest); err != nil || len(manifest.Languages) != 4 {
		t.Fatal("languages", err)
	}
	for _, lang := range manifest.Languages {
		grammar, err := os.ReadFile(filepath.Join("../../..", lang.Grammar.Path))
		if err != nil || !json.Valid(grammar) {
			t.Fatal(lang.ID, err)
		}
		for _, enabled := range []bool{true, false} {
			input, _ := json.Marshal(map[string]any{"serverID": lang.ID, "settings": map[string]bool{"singleThreaded": enabled}})
			plan, err := Resolve(input, nil)
			if err != nil {
				t.Fatal(err)
			}
			encoded, _ := json.Marshal(plan)
			if strings.Contains(string(encoded), "GOMAXPROCS") != enabled {
				t.Fatal(string(encoded))
			}
		}
	}
	for _, bad := range []string{"{", "{}", `{"serverID":"other"}`} {
		if _, err := Resolve([]byte(bad), nil); err == nil {
			t.Fatal(bad)
		}
	}
}
