package cursor

import (
	"slices"
	"testing"

	"github.com/Dev-2A/sky-tip/internal/weather"
)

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

func TestPaths(t *testing.T) {
	if !slices.Equal(Sizes, []int{32, 48}) {
		t.Errorf("크기 = %v, 기대한 값 = [32 48]", Sizes)
	}
	if got := Path(48, weather.Rain, Arrow); got != "48/rain/arrow.ani" {
		t.Errorf("움직이는 커서 위치 = %s", got)
	}
	if got := Path(32, weather.Sun, Move); got != "32/sun/move.cur" {
		t.Errorf("멈춘 커서 위치 = %s", got)
	}
	if got := IconPath(weather.Fog); got != "icon/fog.ico" {
		t.Errorf("아이콘 위치 = %s", got)
	}
}
