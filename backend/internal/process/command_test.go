package process

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestStreamKeepsRunes(t *testing.T) {
	var chunks []string
	out := capture{limit: 1 << 20, stream: func(s string) { chunks = append(chunks, s) }}
	text := strings.Repeat("构建", chunkLimit/3) + "完成"
	raw := []byte(text)
	for i := 0; i < len(raw); i += 7 {
		if _, e := out.Write(raw[i:min(i+7, len(raw))]); e != nil {
			t.Fatal(e)
		}
	}
	out.flush()
	for _, c := range chunks {
		if !utf8.ValidString(c) || strings.ContainsRune(c, utf8.RuneError) || len(c) > chunkLimit {
			t.Fatalf("bad chunk of %d bytes", len(c))
		}
	}
	if strings.Join(chunks, "") != text || out.String() != text {
		t.Fatal("output differs")
	}
}

func TestStreamSplitsLargeWrites(t *testing.T) {
	var chunks []string
	out := capture{limit: 16, stream: func(s string) { chunks = append(chunks, s) }}
	text := strings.Repeat("a", 3*chunkLimit+5)
	if _, e := out.Write([]byte(text)); e != nil {
		t.Fatal(e)
	}
	out.flush()
	if len(chunks) != 4 || strings.Join(chunks, "") != text || out.String() != text[:16] || !out.overflow {
		t.Fatal(len(chunks), out.overflow)
	}
}
