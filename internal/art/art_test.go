package art

import (
	"image"
	"math"
	"testing"

	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

func TestParsePath(t *testing.T) {
	lines := parsePath("M1 2h3v4l-1-.5zM5 5a2 2 0 1 1 4 0")
	if len(lines) != 2 {
		t.Fatalf("선 = %d개, 기대한 값 = 2개", len(lines))
	}
	want := []Point{{1, 2}, {4, 2}, {4, 6}, {3, 5.5}}
	for i, p := range lines[0].points {
		if p != want[i] {
			t.Errorf("%d번째 점 = %v, 기대한 값 = %v", i, p, want[i])
		}
	}
	if !lines[0].closed || lines[1].closed {
		t.Error("z가 있는 선만 닫혀야 해")
	}
	for _, p := range lines[1].points {
		if r := math.Hypot(p.X-7, p.Y-5); math.Abs(r-2) > 1e-9 {
			t.Errorf("호의 점 %v이 원에서 벗어났어: 반지름 %g", p, r)
		}
	}
}

// 모든 날씨와 커서를 그려 보고, 그림이 비었거나 클릭 지점이 엉뚱한 곳에 있지 않은지 본다.
func TestEveryCursor(t *testing.T) {
	roles := append([]cursor.Role{cursor.TextPlain}, cursor.All...)
	for _, w := range weather.All {
		for _, role := range roles {
			img := Render(Cursor(w, role, 0), 32)
			hot := Hotspot(role, 32)

			found := false
			for y := hot.Y - 1; y <= hot.Y+1; y++ {
				for x := hot.X - 1; x <= hot.X+1; x++ {
					found = found || img.NRGBAAt(x, y).A > 0
				}
			}
			if !found {
				t.Errorf("%s/%s: 클릭 지점 %v 근처에 그림이 없어", w, role, hot)
			}

			moving := string(img.Pix) != string(Render(Cursor(w, role, 1), 32).Pix)
			if moving != role.HasWeather() {
				t.Errorf("%s/%s: 움직임 = %v, 기대한 값 = %v", w, role, moving, role.HasWeather())
			}
		}
	}
}

func TestHotspotScales(t *testing.T) {
	if got := Hotspot(cursor.Hand, 48); got != image.Pt(9, 2) {
		t.Errorf("링크 커서 48픽셀 클릭 지점 = %v, 기대한 값 = (9, 2)", got)
	}
}

func TestSandFollowsWeather(t *testing.T) {
	if Sand(weather.Rain) != "#4f9bf0" || Sand(weather.Sun) != "#ffc94d" {
		t.Error("모래 색이 날씨와 달라")
	}
}

func TestIconFillsCanvas(t *testing.T) {
	for _, w := range weather.All {
		area := box{ViewBox, ViewBox, 0, 0}
		for _, s := range Icon(w) {
			b := s.bounds()
			area = box{min(area.left, b.left), min(area.top, b.top), max(area.right, b.right), max(area.bottom, b.bottom)}
		}
		longest := max(area.right-area.left, area.bottom-area.top)
		if math.Abs(longest-ViewBox) > 0.01 || area.left < -0.01 || area.top < -0.01 {
			t.Errorf("%s: 아이콘이 도화지에 맞지 않아: %+v", w, area)
		}
	}
}
