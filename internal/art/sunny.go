package art

import (
	"image/color"
	"math"
)

var (
	ink     = color.NRGBA{R: 0x22, G: 0x30, B: 0x4d, A: 0xff}
	white   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	sunFill = color.NRGBA{R: 0xff, G: 0xc9, B: 0x4d, A: 0xff}
	sunLine = color.NRGBA{R: 0xf0, G: 0x9a, B: 0x1a, A: 0xff}
)

// SunnyArrow는 해가 붙은 기본 화살표.
func SunnyArrow() []Shape {
	arrow := Shape{
		Points: []Point{{1.5, 1.5}, {1.5, 18.5}, {5.6, 14.6}, {8.3, 20.8}, {11.2, 19.5}, {8.6, 13.5}, {14.2, 13.5}},
		Closed: true,
		Fill:   white,
		Stroke: ink,
		Width:  1.3,
	}
	return append([]Shape{arrow}, sun(Point{24, 8})...)
}

// sun은 햇살 8개와 동그라미를 만듦.
func sun(center Point) []Shape {
	var shapes []Shape
	for i := range 8 {
		angle := float64(i) * math.Pi / 4
		shapes = append(shapes, Shape{
			Points: []Point{onCircle(center, 5.4, angle), onCircle(center, 6.8, angle)},
			Stroke: sunLine,
			Width:  1.5,
		})
	}

	circle := Shape{Closed: true, Fill: sunFill, Stroke: sunLine, Width: 1}
	const corners = 48 // 48각형이면 이 크기에서는 동그라미로 보임
	for i := range corners {
		circle.Points = append(circle.Points, onCircle(center, 3.7, float64(i)*2*math.Pi/corners))
	}
	return append(shapes, circle)
}

func onCircle(center Point, radius, angle float64) Point {
	return Point{center.X + radius*math.Sin(angle), center.Y - radius*math.Cos(angle)}
}
