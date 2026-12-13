package msg

import "testing"

func TestLocale(t *testing.T) {
	t.Cleanup(func() { chinese.Store(false) })
	if e := Error("demo.failed", "Failed.", "失败。"); e.Message() != "Failed." || e.Code() != "demo.failed" {
		t.Fatal(e)
	}
	chinese.Store(true)
	if e := Error("demo.failed", "Failed.", "失败。"); e.Message() != "失败。" {
		t.Fatal(e)
	}
}
