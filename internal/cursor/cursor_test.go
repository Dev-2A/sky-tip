package cursor

import "testing"

func TestRoles(t *testing.T) {
	if len(All) != 13 {
		t.Errorf("커서 = %d종, 기대한 값 = 13종", len(All))
	}

	seen := map[uint32]Role{}
	weathered := 0
	for _, role := range All {
		id := role.ID()
		if id == 0 {
			t.Errorf("%s: Windows 번호가 없어", role)
		}
		if other, ok := seen[id]; ok {
			t.Errorf("%s와 %s의 번호가 같아: %d", role, other, id)
		}
		seen[id] = role
		if role.HasWeather() {
			weathered++
		}
	}
	if weathered != 5 {
		t.Errorf("날씨 그림이 붙는 커서 = %d종, 기대한 값 = 5종", weathered)
	}
}
