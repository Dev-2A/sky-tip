package art

import (
	"fmt"
	"image/color"
	"math"
	"regexp"
	"strconv"
)

// matrix는 SVG의 transform. (x, y)를 (a*x+c*y+e, b*x+d*y+f)로 옮김.
type matrix struct{ a, b, c, d, e, f float64 }

var identity = matrix{a: 1, d: 1}

func (m matrix) apply(p Point) Point {
	return Point{m.a*p.X + m.c*p.Y + m.e, m.b*p.X + m.d*p.Y + m.f}
}

func (m matrix) then(n matrix) matrix {
	return matrix{
		a: m.a*n.a + m.c*n.b, b: m.b*n.a + m.d*n.b,
		c: m.a*n.c + m.c*n.d, d: m.b*n.c + m.d*n.d,
		e: m.a*n.e + m.c*n.f + m.e, f: m.b*n.e + m.d*n.f + m.f,
	}
}

func (m matrix) translate(x, y float64) matrix { return m.then(matrix{a: 1, d: 1, e: x, f: y}) }
func (m matrix) scale(k float64) matrix        { return m.then(matrix{a: k, d: k}) }

// rotate는 center를 중심으로 시계 방향으로 돌림.
func (m matrix) rotate(degrees float64, center Point) matrix {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return m.translate(center.X, center.Y).
		then(matrix{a: cos, b: sin, c: -sin, d: cos}).
		translate(-center.X, -center.Y)
}

// style은 색과 선 굵기. 빈 문자열이면 칠하지 않음.
type style struct {
	fill, stroke string
	width        float64
	opacity      float64 // 0이면 1(불투명)로 본다
}

// path는 SVG path 문자열을 도형으로 바꿈. M이 여러 번 나오면 도형도 여러 개가 됨.
func path(d string, st style, m matrix) []Shape {
	base := Shape{
		Fill:   hex(st.fill, st.opacity),
		Stroke: hex(st.stroke, st.opacity),
		Width:  st.width * math.Hypot(m.a, m.b),
	}

	var shapes []Shape
	for _, line := range parsePath(d) {
		s := base
		s.Closed = line.closed
		for _, p := range line.points {
			s.Points = append(s.Points, m.apply(p))
		}
		shapes = append(shapes, s)
	}
	return shapes
}

func circle(center Point, r float64, st style, m matrix) []Shape {
	// 왼쪽 끝에서 출발해 반 바퀴씩 두 번 돈다.
	d := fmt.Sprintf("M%g %ga%g %g 0 1 1 %g 0a%g %g 0 1 1 %g 0z", center.X-r, center.Y, r, r, 2*r, r, r, -2*r)
	return path(d, st, m)
}

// hex는 "#rrggbb"를 색으로 바꿈.
func hex(s string, opacity float64) color.NRGBA {
	if s == "" {
		return color.NRGBA{}
	}
	n, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		panic("잘못된 색: " + s)
	}
	if opacity == 0 {
		opacity = 1
	}
	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: uint8(math.Round(opacity * 255))}
}

type polyline struct {
	points []Point
	closed bool
}

var (
	pathToken = regexp.MustCompile(`[A-Za-z]|[-+]?(?:\d+\.?\d*|\.\d+)`)
	argCount  = map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'Q': 4, 'T': 2, 'A': 7, 'Z': 0}
)

// 그림 문자열은 코드에 적힌 상수라, 잘못 적으면 바로 드러나게 panic 사용.
func parsePath(d string) []polyline {
	var lines []polyline
	var pos, start, control Point
	var command, previous byte

	add := func(p Point) {
		last := &lines[len(lines)-1]
		last.points = append(last.points, p)
		pos = p
	}

	tokens := pathToken.FindAllString(d, -1)
	for i := 0; i < len(tokens); {
		if first := tokens[i][0] | 0x20; first >= 'a' && first <= 'z' {
			command = tokens[i][0]
			i++
		}
		upper := command &^ 0x20
		count, known := argCount[upper]
		if !known || i+count > len(tokens) {
			panic("읽을 수 없는 path: " + d)
		}
		var v [7]float64
		for j := range count {
			n, err := strconv.ParseFloat(tokens[i+j], 64)
			if err != nil {
				panic("읽을 수 없는 path: " + d)
			}
			v[j] = n
		}
		i += count

		var origin Point // 소문자 명령이면 지금 위치를 더함
		if command != upper {
			origin = pos
		}
		at := func(j int) Point { return Point{origin.X + v[j], origin.Y + v[j+1]} }

		switch upper {
		case 'M':
			lines = append(lines, polyline{})
			add(at(0))
			start = pos
			command-- // M 뒤에 이어지는 좌표는 L(소문자면 l)로 본다
		case 'L':
			add(at(0))
		case 'H':
			add(Point{origin.X + v[0], pos.Y})
		case 'V':
			add(Point{pos.X, origin.Y + v[0]})
		case 'Q', 'T':
			end := at(0)
			if upper == 'Q' {
				control, end = at(0), at(2)
			} else if previous == 'Q' || previous == 'T' {
				control = Point{2*pos.X - control.X, 2*pos.Y - control.Y} // 앞 곡선을 부드럽게 잇는다
			} else {
				control = pos
			}
			from := pos
			const steps = 12
			for s := 1; s <= steps; s++ {
				t := float64(s) / steps
				add(Point{
					X: (1-t)*(1-t)*from.X + 2*(1-t)*t*control.X + t*t*end.X,
					Y: (1-t)*(1-t)*from.Y + 2*(1-t)*t*control.Y + t*t*end.Y,
				})
			}
		case 'A': // 체험판의 호는 모두 정원이라 가로 반지름만 씀
			for _, p := range arc(pos, at(5), v[0], v[3] != 0, v[4] != 0) {
				add(p)
			}
		case 'Z':
			lines[len(lines)-1].closed = true
			pos = start
		}
		previous = upper
	}
	return lines
}

// arc는 두 점을 잇는 원의 일부를 짧은 선들로 나눔.
func arc(from, to Point, r float64, large, sweep bool) []Point {
	dx, dy := to.X-from.X, to.Y-from.Y
	chord := math.Hypot(dx, dy)
	if chord == 0 {
		return nil
	}
	r = max(r, chord/2) // 반지름이 모자라면 SVG 규칙대로 키운다

	// 두 점의 가운데에서 수직으로 h만큼 떨어진 곳이 원의 중심.
	h := math.Sqrt(r*r - chord*chord/4)
	if large == sweep {
		h = -h
	}
	center := Point{(from.X+to.X)/2 - dy/chord*h, (from.Y+to.Y)/2 + dx/chord*h}

	begin := math.Atan2(from.Y-center.Y, from.X-center.X)
	turn := math.Atan2(to.Y-center.Y, to.X-center.X) - begin
	if sweep && turn < 0 {
		turn += 2 * math.Pi
	} else if !sweep && turn > 0 {
		turn -= 2 * math.Pi
	}

	steps := int(math.Ceil(math.Abs(turn) / (math.Pi / 24)))
	points := make([]Point, 0, steps)
	for i := 1; i < steps; i++ {
		sin, cos := math.Sincos(begin + turn*float64(i)/float64(steps))
		points = append(points, Point{center.X + r*cos, center.Y + r*sin})
	}
	return append(points, to)
}
