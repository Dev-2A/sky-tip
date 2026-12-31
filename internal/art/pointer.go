// 이 파일에 적힌 그림의 모양과 색은 MIT가 아니라 CC BY-NC 4.0을 따른다. (LICENSE-ART.md)

package art

import (
	"fmt"
	"image"
	"math"

	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

// Frames는 날씨 그림이 움직이는 장 수.
const Frames = 4

const (
	ink   = "#22304d"
	white = "#ffffff"
)

// outline은 거의 모든 커서가 같이 쓰는 테두리.
func outline(fill string) style { return style{fill: fill, stroke: ink, width: 1.3} }

// Cursor는 커서 한 장을 이루는 도형들을 만듦. frame은 0부터 Frames-1까지.
func Cursor(w weather.Kind, role cursor.Role, frame int) []Shape {
	shapes := pointer(role, tint(w, role), Sand(w), float64(frame))
	if role.HasWeather() {
		shapes = append(shapes, sky(w, frame)...)
	}
	return shapes
}

// Hotspot은 실제로 클릭되는 지점(픽셀).
func Hotspot(role cursor.Role, size int) image.Point {
	hot := Point{12, 11}
	switch role {
	case cursor.Arrow, cursor.Busy:
		hot = Point{1, 1}
	case cursor.Text, cursor.TextPlain:
		hot = Point{7, 12}
	case cursor.Hand:
		hot = Point{6, 1}
	case cursor.Wait:
		hot = Point{9, 12}
	case cursor.Up:
		hot = Point{12, 1}
	}
	scale := float64(size) / ViewBox
	return image.Pt(int(math.Round(hot.X*scale)), int(math.Round(hot.Y*scale)))
}

// Sand는 모래시계의 모래 색.
func Sand(w weather.Kind) string {
	switch w {
	case weather.Sun, weather.Partly:
		return "#ffc94d"
	case weather.Night, weather.PartlyNight:
		return "#a48cf0"
	case weather.Snow:
		return "#a9d3fb"
	case weather.Thunder:
		return "#f7c52f"
	case weather.Cloud:
		return "#a9b8cd"
	case weather.Fog:
		return "#b9c4d3"
	default: // 약한 비, 강한 비
		return "#4f9bf0"
	}
}

// tint는 커서 안쪽 색. 밤에는 연보라, 눈 올 때 그림 없는 커서는 하늘색.
func tint(w weather.Kind, role cursor.Role) string {
	switch {
	case w.IsNight():
		return "#dcd8ff"
	case w == weather.Snow && !role.HasWeather():
		return "#e3f1ff"
	default:
		return white
	}
}

const (
	arrowPath = "M1.5 1.500V18.500L5.600 14.600L8.300 20.800L11.200 19.500L8.600 13.500H14.200Z"
	textPath  = "M4 2.500Q7 2.500 7.500 4Q8 2.500 11 2.500M7.500 4V20M4 21.500Q7 21.500 7.500 20Q8 21.500 11 21.500"
	handPath  = "M5 12V3.200Q5 1.500 6.500 1.500T8 3.200V9Q9.500 8 10.600 9.400Q12 8.600 13 10Q15 9.600 15 11.800V16Q15 21.500 10 21.500H8.500Q6.500 21.500 5 19L1.800 14.200Q1.200 12.600 2.600 12.200T5 13.500Z"
	twoWay    = "M1 11L6.500 5.500V9H17.500V5.500L23 11L17.500 16.500V13H6.500V16.500Z"
	movePath  = "M12 0L16 4.500H13.500V9.500H18.500V7L23 11L18.500 15V12.500H13.500V17.500H16L12 22L8 17.500H10.500V12.500H5.500V15L1 11L5.500 7V9.500H10.500V4.500H8Z"
	crossPath = "M11 1H13V10H22V12H13V21H11V12H2V10H11Z"
	upPath    = "M12 1L19 9H14.500V21H9.500V9H5Z"
	noPath    = "M12 2A9 9 0 1 1 11.990 2ZM6 5.300L18 16.700"
)

// pointer는 날씨 그림을 뺀 커서 모양.
func pointer(role cursor.Role, fill, sand string, frame float64) []Shape {
	turned := func(degrees float64) matrix { return identity.rotate(degrees, Point{12, 11}) }

	switch role {
	case cursor.Arrow:
		return path(arrowPath, outline(fill), identity)
	case cursor.Text, cursor.TextPlain:
		return append(
			path(textPath, style{stroke: white, width: 3.6}, identity),
			path(textPath, outline(""), identity)...)
	case cursor.Hand:
		return path(handPath, outline(fill), identity)
	case cursor.Wait:
		return hourglass(sand, frame, identity.translate(1.5, 1))
	case cursor.Busy:
		return append(
			path(arrowPath, outline(fill), identity),
			hourglass(sand, frame, identity.translate(-0.3, 20).scale(0.54))...)
	case cursor.Move:
		return path(movePath, outline(fill), identity)
	case cursor.EW:
		return path(twoWay, outline(fill), identity)
	case cursor.NS:
		return path(twoWay, outline(fill), turned(90))
	case cursor.NWSE:
		return path(twoWay, outline(fill), turned(45))
	case cursor.NESW:
		return path(twoWay, outline(fill), turned(-45))
	case cursor.Cross:
		return path(crossPath, outline(fill), identity)
	case cursor.Up:
		return path(upPath, outline(fill), identity)
	case cursor.No:
		return append(
			path(noPath, style{stroke: ink, width: 4.6}, identity),
			path(noPath, style{stroke: "#ff8d86", width: 2.2}, identity)...)
	}
	panic("모르는 커서: " + string(role))
}

// hourglass는 모래시계. frame이 커질수록 위쪽 모래가 줄고 아래쪽 모래가 쌓임.
func hourglass(sand string, frame float64, m matrix) []Shape {
	k := frame / 3
	upper := fmt.Sprintf("M%g %gH%gQ11 7.5 8 10.2Q5 7.5 %g %gZ", 4.3+k*1.5, 4.5+k*4, 11.7-k*1.5, 4.3+k*1.5, 4.5+k*4)
	lower := fmt.Sprintf("M4.2 19.4Q4.5 %g 8 %gQ11.5 %g 11.8 19.4Z", 18.2-k*3, 17.6-k*4, 18.2-k*3)

	var shapes []Shape
	shapes = append(shapes, path("M2 1.5H14M2 20.5H14", style{stroke: ink, width: 2.2}, m)...)
	shapes = append(shapes, path("M3.300 2V5.500Q3.300 8 7 11Q3.300 14 3.300 16.500V20H12.700V16.500Q12.700 14 9 11Q12.700 8 12.700 5.500V2Z", outline(white), m)...)
	shapes = append(shapes, path(upper, style{fill: sand}, m)...)
	return append(shapes, path(lower, style{fill: sand}, m)...)
}
