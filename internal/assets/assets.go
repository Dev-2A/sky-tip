// Package assets는 미리 만들어 둔 커서 파일을 exe 안에 넣음.
// 파일은 "go run ./cmd/gencursors"로 만듦.
package assets

import (
	"embed"
	"fmt"

	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

//go:embed files
var files embed.FS

// Load는 날씨와 커서에 맞는 파일 내용을 꺼냄.
func Load(size int, w weather.Kind, role cursor.Role) ([]byte, error) {
	data, err := files.ReadFile("files/" + cursor.Path(size, w, role))
	if err != nil {
		return nil, fmt.Errorf("%d픽셀 %s %s 커서가 없어: %w", size, w, role, err)
	}
	return data, nil
}

// Icon은 날씨에 맞는 트레이 아이콘을 꺼냄.
func Icon(w weather.Kind) ([]byte, error) {
	return files.ReadFile("files/" + cursor.IconPath(w))
}
