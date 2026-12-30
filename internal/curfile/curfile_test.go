package curfile

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

func TestEncode(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	img.SetNRGBA(0, 31, color.NRGBA{R: 1, G: 2, B: 3, A: 255}) // 왼쪽 아래

	data, err := Encode(img, image.Pt(1, 2))
	if err != nil {
		t.Fatal(err)
	}

	if want := 22 + 40 + 32*32*4 + 4*32; len(data) != want {
		t.Errorf("파일 크기 = %d, 기대한 값 = %d", len(data), want)
	}
	if kind := binary.LittleEndian.Uint16(data[2:]); kind != 2 {
		t.Errorf("종류 = %d, 커서는 2여야 해", kind)
	}
	x, y := binary.LittleEndian.Uint16(data[10:]), binary.LittleEndian.Uint16(data[12:])
	if x != 1 || y != 2 {
		t.Errorf("클릭 지점 = (%d, %d), 기대한 값 = (1, 2)", x, y)
	}
	if got := [4]byte(data[62:66]); got != [4]byte{3, 2, 1, 255} {
		t.Errorf("첫 픽셀 = %v, 왼쪽 아래 픽셀이 파랑·초록·빨강 순서로 와야 해", got)
	}
}

func TestEncodeRejectsBadInput(t *testing.T) {
	if _, err := Encode(image.NewNRGBA(image.Rect(0, 0, 32, 16)), image.Pt(0, 0)); err == nil {
		t.Error("정사각형이 아닌데 통과했어")
	}
	if _, err := Encode(image.NewNRGBA(image.Rect(0, 0, 32, 32)), image.Pt(32, 0)); err == nil {
		t.Error("클릭 지점이 그림 밖인데 통과했어")
	}
}
