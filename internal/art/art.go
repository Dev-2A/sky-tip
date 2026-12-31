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
	pixel := float64(ViewBox) / float64(size)
	step := pixel / samples

	boxes := make([]box, len(shapes))
	for i, s := range shapes {
		boxes[i] = s.bounds()
	}

	near := make([]Shape, 0, len(shapes))
	for y := range size {
		for x := range size {
			left, top := float64(x)*pixel, float64(y)*pixel

			// 이 픽셀 근처에 있는 도형만 계산해서 시간을 아낌.
			near = near[:0]
			for i, b := range boxes {
				if b.touches(left, top, pixel) {
					near = append(near, shapes[i])
				}
			}
			if len(near) == 0 {
				continue
			}

			var sum paint
			for i := range samples * samples {
				c := paintAt(near, Point{
					X: left + (float64(i%samples)+0.5)*step,
					Y: top + (float64(i/samples)+0.5)*step,
				})
				sum.r += c.r
				sum.g += c.g
				sum.b += c.b
				sum.a += c.a
			}
			if sum.a == 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(sum.r / sum.a)),
				G: uint8(math.Round(sum.g / sum.a)),
				B: uint8(math.Round(sum.b / sum.a)),
				A: uint8(math.Round(sum.a / (samples * samples) * 255)),
			})
		}
	}
	return img
}

// paint는 겹쳐 칠하는 중이 색. r, g, b에는 불투명도 a(0~1)가 이미 곱해져 있음.
type paint struct{ r, g, b, a float64 }

// over는 지금 색 위에 c를 덧칠함.
func (p paint) over(c color.NRGBA) paint {
	a := float64(c.A) / 255
	return paint{
		r: float64(c.R)*a + p.r*(1-a),
		g: float64(c.G)*a + p.g*(1-a),
		b: float64(c.B)*a + p.b*(1-a),
		a: a + p.a*(1-a),
	}
}

// paintAt은 한 지점의 색을 아래 도형부터 차례로 칠해서 구함.
func paintAt(shapes []Shape, p Point) paint {
	var result paint
	for _, s := range shapes {
		switch {
		case s.Stroke.A > 0 && s.nearLine(p):
			result = result.over(s.Stroke)
		case s.Fill.A > 0 && s.contains(p):
			result = result.over(s.Fill)
		}
	}
	return result
}

// nearLine은 점이 선 굵기 안에 들어오는지 확인.
// 거리로 선을 그리면 SVG의 round 끝·모서리와 같은 모양이 됨.
func (s Shape) nearLine(p Point) bool {
	limit := s.Width * s.Width / 4 // 제곱끼리 비교하면 느린 제곱근 계산을 안 해도 됨
	for i := 1; i < len(s.Points); i++ {
		if squaredDistance(p, s.Points[i-1], s.Points[i]) <= limit {
			return true
		}
	}
	return s.Closed && squaredDistance(p, s.Points[len(s.Points)-1], s.Points[0]) <= limit
}

// contains는 점이 도형 안에 있는지 확인. 옆으로 선을 그어 테두리와 만나는 횟수가 홀수면 안쪽.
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

// squaredDistance는 점 p와 선분 ab 사이 거리의 제곱.
func squaredDistance(p, a, b Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	length := dx*dx + dy*dy
	t := 0.0
	if length > 0 {
		t = ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / length
		t = max(0, min(1, t))
	}
	x, y := p.X-(a.X+t*dx), p.Y-(a.Y+t*dy)
	return x*x + y*y
}

// box는 도형을 감싸는 네모.
type box struct{ left, top, right, bottom float64 }

func (s Shape) bounds() box {
	b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range s.Points {
		b.left, b.right = min(b.left, p.X), max(b.right, p.X)
		b.top, b.bottom = min(b.top, p.Y), max(b.bottom, p.Y)
	}
	half := s.Width / 2
	return box{b.left - half, b.top - half, b.right + half, b.bottom + half}
}

func (b box) touches(left, top, pixel float64) bool {
	return b.left <= left+pixel && b.right >= left && b.top <= top+pixel && b.bottom >= top
}
