package art

import "testing"

func TestSunnyArrow(t *testing.T) {
	for _, size := range []int{32, 48, 64} {
		img := Render(SunnyArrow(), size)
		scale := float64(size) / ViewBox

		tests := []struct {
			name string
			x, y float64 // SVG 좌표
			want any
		}{
			{"화살표 안쪽은 흰색", 4, 11, white},
			{"해 가운데는 노란색", 24, 8, sunFill},
			{"오른쪽 아래는 투명", 30, 30, nil},
		}
		for _, tt := range tests {
			got := img.NRGBAAt(int(tt.x*scale), int(tt.y*scale))
			if tt.want == nil {
				if got.A != 0 {
					t.Errorf("%d픽셀, %s: 투명해야 하는데 %v", size, tt.name, got)
				}
				continue
			}
			if got != tt.want {
				t.Errorf("%d픽셀, %s: %v, 기대한 값 %v", size, tt.name, got, tt.want)
			}
		}
	}
}
