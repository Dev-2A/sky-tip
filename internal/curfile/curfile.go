// Package curfile은 그림을 Windows 커서 파일(.cur). 형식으로 바꿈.
package curfile

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
)

// Encode는 정사각형 그림을 .cur 내용으로 바꿈. hotspot은 실제로 클릭되는 지점(픽셀).
func Encode(img *image.NRGBA, hotspot image.Point) ([]byte, error) {
	size := img.Rect.Dx()
	if size != img.Rect.Dy() || size < 1 || size > 256 {
		return nil, fmt.Errorf("커서 그림은 256픽셀 이하 정사각형이어야 해: %v", img.Rect)
	}
	if !hotspot.In(image.Rect(0, 0, size, size)) {
		return nil, fmt.Errorf("클릭 지점 %v이 %d픽셀 그림 밖에 있어", hotspot, size)
	}

	const headerSize = 6 + 16 // 파일 머리말 + 그림 정보 하나
	const infoSize = 40       // BITMAPINFOHEADER
	maskRow := (size + 31) / 32 * 4
	dataSize := infoSize + size*size*4 + maskRow*size

	var buf bytes.Buffer
	// bytes.Buffer에 쓰는 것은 실패하지 않으므로 오류를 확인하지 않음.
	write := func(values ...any) {
		for _, v := range values {
			binary.Write(&buf, binary.LittleEndian, v)
		}
	}

	// 파일 머리말: 예약, 종류(2 = 커서), 그림 수
	write(uint16(0), uint16(2), uint16(1))
	// 그림 정보: 가로, 세로(256은 0으로 적음), 색 수, 예약, 클릭 지점 x·y, 크기, 시작 위치
	write(uint8(size), uint8(size), uint8(0), uint8(0),
		uint16(hotspot.X), uint16(hotspot.Y), uint32(dataSize), uint32(headerSize))
	// BITMAPINFOHEADER: 높이는 그림 + 마스크라서 두 배로 적음.
	write(uint32(infoSize), int32(size), int32(size*2), uint16(1), uint16(32),
		uint32(0), uint32(0), int32(0), int32(0), uint32(0), uint32(0))

	// 색: 맨 아래 줄부터 파랑, 초록, 빨강, 투명도 순서
	for y := size - 1; y >= 0; y-- {
		for x := range size {
			c := img.NRGBAAt(img.Rect.Min.X+x, img.Rect.Min.Y+y)
			buf.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	// 마스크: 투명한 픽셀은 1
	for y := size - 1; y >= 0; y-- {
		row := make([]byte, maskRow)
		for x := range size {
			if img.NRGBAAt(img.Rect.Min.X+x, img.Rect.Min.Y+y).A == 0 {
				row[x/8] |= 0x80 >> (x % 8)
			}
		}
		buf.Write(row)
	}
	return buf.Bytes(), nil
}

// EncodeIcon은 그림을 아이콘 파일(.ico)로 바꿈.
// .cur와 거의 같고, 종류 번호와 클릭 지점 자리에 적는 값만 다름.
func EncodeIcon(img *image.NRGBA) ([]byte, error) {
	data, err := Encode(img, image.Point{})
	if err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint16(data[2:], 1)   // 종류: 1 = 아이콘
	binary.LittleEndian.PutUint16(data[10:], 1)  // 면 수
	binary.LittleEndian.PutUint16(data[12:], 32) // 색 비트
	return data, nil
}
