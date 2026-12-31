// 이 파일에 적힌 그림의 모양과 색은 MIT가 아니라 CC BY-NC 4.0을 따른다. (LICENSE-ART.md)

package art

import (
	"fmt"

	"github.com/Dev-2A/sky-tip/internal/weather"
)

var (
	moonStyle = style{fill: "#ffe08a", stroke: "#c9952c", width: 1.1}
	sunStyle  = style{fill: "#ffc94d", stroke: "#f09a1a", width: 1}
)

// sky는 커서 옆에 붙는 날씨 그림.
func sky(w weather.Kind, frame int) []Shape {
	f := float64(frame)
	// step은 빗방울이나 눈송이마다 떨어지는 순서를 어긋나게 한다.
	step := func(offset int) float64 { return float64((frame + offset) % Frames) }
	sway := float64(frame%2) * 0.5

	var shapes []Shape
	add := func(more []Shape) { shapes = append(shapes, more...) }

	switch w {
	case weather.Sun:
		center := Point{24, 8}
		add(rays("M24 2.6V1.2", 1.5, center, f))
		add(circle(center, 3.7, sunStyle, identity))

	case weather.Night:
		add(path("M25.500 2.200a6 6 0 1 0 4.300 8.600a5 5 0 0 1-4.300-8.600z", moonStyle, identity))
		// 별은 두 장마다 밝아졌다 흐려진다.
		y, opacity := 13.6, 0.55
		if frame%2 == 1 {
			y, opacity = 13, 1
		}
		star := fmt.Sprintf("M18.5 %gl.9 2.2 2.2.9-2.2.9-.9 2.2-.9-2.2-2.2-.9 2.2-.9z", y)
		add(path(star, style{fill: "#b39bf5", stroke: "#7a5fd0", width: 0.7, opacity: opacity}, identity))

	case weather.Partly:
		center := Point{22, 6}
		add(rays("M22 1.4v-1.2", 1.4, center, f))
		add(circle(center, 2.9, sunStyle, identity))
		add(cloud(18+sway, 6, 0.92, white, "#5f86bd"))

	case weather.PartlyNight:
		add(path("M23.500 .9a5.200 5.200 0 1 0 3.700 7.400a4.300 4.300 0 0 1-3.700-7.400z", moonStyle, identity))
		add(cloud(18+sway, 6, 0.92, "#e3e0fb", "#6d68b8"))

	case weather.Cloud:
		add(cloud(20+f*0.35, 0, 0.8, "#c3cddb", "#66788f"))
		add(cloud(16.5-f*0.2+0.4, 5, 1, "#e6ebf2", "#66788f"))

	case weather.Fog:
		drift := []float64{0, 0.7, 1.2, 0.7}[frame]
		for i, y := range []float64{3, 7.5, 12} {
			x := 17.5 + drift
			if i == 1 { // 가운데 줄은 반대로 움직인다
				x = 18.5 - drift
			}
			add(path(fmt.Sprintf("M%g %gq1.7-2.2 3.4 0t3.4 0t3.4 0", x, y), style{stroke: "#7f91aa", width: 1.9}, identity))
		}

	case weather.Rain:
		add(cloud(17, 0, 1, "#d5e4f8", "#5f86bd"))
		for _, drop := range []struct {
			x      float64
			offset int
		}{{20.5, 0}, {24, 2}, {27.5, 1}} {
			d := fmt.Sprintf("M%g %gv2.6", drop.x, 12+step(drop.offset)*2.3)
			add(path(d, style{stroke: "#3b8ae6", width: 1.6}, identity))
		}

	case weather.Heavy:
		add(cloud(17, 0, 1, "#8fa6c6", "#3f5b85"))
		for i, offset := range []int{0, 2, 1, 3} {
			d := fmt.Sprintf("M%d %gl-1.5 4.4", 20+i*3, 11.5+step(offset)*2.2)
			add(path(d, style{stroke: "#1f6fd6", width: 1.7}, identity))
		}

	case weather.Snow:
		flake := identity.translate(23.5, 8).rotate(f*7.5, Point{})
		// 흰 선을 굵게 깔고 파란 선을 얹어서 어떤 배경에서도 보이게 한다.
		for _, line := range []style{{stroke: white, width: 3.2}, {stroke: "#3f86dc", width: 1.3}} {
			for i := range 6 {
				add(path("M0 0V-6M-1.900-5.400L0-3.600L1.900-5.400", line, flake.rotate(float64(i)*60, Point{})))
			}
		}
		for _, dot := range []struct {
			x      float64
			offset int
		}{{19, 0}, {24, 2}, {28.5, 1}} {
			k := step(dot.offset)
			shake := -0.6
			if int(k)%2 == 1 {
				shake = 0.6
			}
			add(circle(Point{dot.x + shake, 17 + k*3.2}, 1.5, style{fill: white, stroke: "#3f86dc", width: 1}, identity))
		}

	case weather.Thunder:
		add(cloud(17, 0, 1, "#77839c", "#39435c"))
		bolt := "#ffd23e"
		if frame == 1 { // 한 장만 번쩍인다
			bolt = "#fff6cf"
		}
		add(path("M24.500 9L20.500 15H23.500L21.500 21L28 13.500H24.700L26.500 9Z", style{fill: bolt, stroke: "#b97f0c", width: 1}, identity))

	default:
		panic("모르는 날씨: " + string(w))
	}
	return shapes
}

// rays는 햇살 하나를 45도씩 돌려 여덟 개로 만듦.
func rays(d string, width float64, center Point, frame float64) []Shape {
	var shapes []Shape
	for i := range 8 {
		m := identity.rotate(frame*11.25+float64(i)*45, center)
		shapes = append(shapes, path(d, style{stroke: "#f09a1a", width: width}, m)...)
	}
	return shapes
}

func cloud(x, y, scale float64, fill, line string) []Shape {
	return path("M2.500 9.500a3 3 0 0 1 .3-6a4.200 4.200 0 0 1 7.800-.4a3.250 3.250 0 0 1 .4 6.400z",
		style{fill: fill, stroke: line, width: 1.1 / scale}, identity.translate(x, y).scale(scale))
}

// Icon은 날씨 그림만 도화지에 꽉 차게 키움. 트레이 아이콘에 사용.
func Icon(w weather.Kind) []Shape {
	shapes := sky(w, 3) // 별이 밝고 빗방울이 고루 퍼진 장
	area := shapes[0].bounds()
	for _, s := range shapes[1:] {
		b := s.bounds()
		area.left, area.right = min(area.left, b.left), max(area.right, b.right)
		area.top, area.bottom = min(area.top, b.top), max(area.bottom, b.bottom)
	}

	width, height := area.right-area.left, area.bottom-area.top
	scale := ViewBox / max(width, height)
	m := identity.translate((ViewBox-width*scale)/2, (ViewBox-height*scale)/2).
		scale(scale).translate(-area.left, -area.top)
	for i := range shapes {
		shapes[i].Width *= scale
		for j, p := range shapes[i].Points {
			shapes[i].Points[j] = m.apply(p)
		}
	}
	return shapes
}
