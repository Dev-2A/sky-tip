package autostart

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestSet(t *testing.T) {
	// 진짜 자동 실행 목록은 건드리지 않고 테스트용 자리에서 확인한다.
	runKey = `Software\sky-tip-test`
	defer registry.DeleteKey(registry.CURRENT_USER, runKey)

	if Enabled() {
		t.Error("등록하기 전인데 켜져 있어")
	}
	for _, on := range []bool{true, true, false, false} { // 두 번씩 해도 괜찮아야 한다
		if err := Set(on); err != nil {
			t.Fatalf("Set(%v): %v", on, err)
		}
		if Enabled() != on {
			t.Errorf("Set(%v) 뒤의 상태가 달라", on)
		}
	}
}
