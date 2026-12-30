// Package art는 커서 그림을 그림. Windows와 상관없는 순수 계산만 있음.
package art

import (
	"image"
	"image/color"
	"math"
)

// ViewBox는 체험판 SVG의 도화지 크기(0 0 32 32).
const ViewBox = 32

// samples는 픽셀 하나를 가로세로 몇 칸으로 나눠 볼지임. 클수록 테두리가 매끈함.
const samples = 8

// Point는 SVG 좌표 하나임.
type Point struct{ X, Y float64 }

// Shape는 점을 이은 도형 하나임. SVG의 <path>와 비슷함.
type Shape struct {
	Points []Point
	Closed bool        // 마지막 점과 첫 점을 이을지
	Fill   color.NRGBA // 투명(빈 값)이면 안 칠함
	Stroke color.NRGBA
	Width  float64 // 선 굵기
}

// Render는 도형들을 순서대로 겹쳐 size×size 그림으로 만듦.
func Render(shapes []Shape, size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	step := float64(ViewBox) / float64(size*samples)

	for y := range size {
		for x := range size {
			var r, g, b, hit float64
			for i := range samples * samples {
				p := Point{
					X: (float64(x*samples+i%samples) + 0.5) * step,
					Y: (float64(y*samples+i/samples) + 0.5) * step,
				}
				c := colorAt(shapes, p)
				if c.A == 0 {
					continue
				}
				r += float64(c.R)
				g += float64(c.G)
				b += float64(c.B)
				hit++
			}
			if hit == 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(r / hit)),
				G: uint8(math.Round(g / hit)),
				B: uint8(math.Round(b / hit)),
				A: uint8(math.Round(hit / (samples * samples) * 255)),
			})
		}
	}
	return img
}

// colorAt은 한 지점에서 맨 위에 보이는 색을 찾음.
func colorAt(shapes []Shape, p Point) color.NRGBA {
	var top color.NRGBA
	for _, s := range shapes {
		switch {
		case s.Stroke.A > 0 && s.distance(p) <= s.Width/2:
			top = s.Stroke
		case s.Fill.A > 0 && s.contains(p):
			top = s.Fill
		}
	}
	return top
}

// distance는 점에서 가장 가까운 선까지의 거리.
// 거리로 선을 그리면 SVG의 round 끝·모서리와 같은 모양이 됨.
func (s Shape) distance(p Point) float64 {
	best := math.Inf(1)
	for i := 1; i < len(s.Points); i++ {
		best = min(best, segmentDistance(p, s.Points[i-1], s.Points[i]))
	}
	if s.Closed {
		best = min(best, segmentDistance(p, s.Points[len(s.Points)-1], s.Points[0]))
	}
	return best
}

// contains는 점이 도형 안에 있는지 봄. 옆으로 선을 그어 테두리와 만나는 횟수가 홀수면 안쪽.
func (s Shape) contains(p Point) bool {
	inside := false
	j := len(s.Points) - 1
	for i, a := range s.Points {
		b := s.Points[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			inside = !inside
		}
		j = i
	}
	return inside
}

func segmentDistance(p, a, b Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	length := dx*dx + dy*dy
	t := 0.0
	if length > 0 {
		t = ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / length
		t = max(0, min(1, t))
	}
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}
