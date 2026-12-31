package curfile

import (
	"bytes"
	"encoding/binary"
)

// EncodeAni는 .cur 여러 장을 움직이는 커서(.ani) 하나로 묶음.
// ticks는 한 장을 보여주는 시간이고, 1은 1/60초.
func EncodeAni(frames [][]byte, ticks uint32) []byte {
	count := uint32(len(frames))

	// 머리말: 크기, 장 수, 순서 수, 가로, 세로, 색 비트, 면 수, 시간, 종류(1 = 커서 파일로 이루어짐)
	var header bytes.Buffer
	binary.Write(&header, binary.LittleEndian, []uint32{36, count, count, 0, 0, 0, 0, ticks, 1})

	list := []byte("fram")
	for _, frame := range frames {
		list = append(list, chunk("icon", frame)...)
	}

	body := []byte("ACON")
	body = append(body, chunk("anih", header.Bytes())...)
	body = append(body, chunk("LIST", list)...)
	return chunk("RIFF", body)
}

// chunk는 이름 4글자 + 길이 + 내용으로 이루어진 RIFF 조각. 길이가 홀수면 한 칸을 채움.
func chunk(name string, data []byte) []byte {
	out := binary.LittleEndian.AppendUint32([]byte(name), uint32(len(data)))
	out = append(out, data...)
	if len(data)%2 == 1 {
		out = append(out, 0)
	}
	return out
}
