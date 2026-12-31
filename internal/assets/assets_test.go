package assets

import (
	"bytes"
	"testing"

	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

func TestEveryFileExists(t *testing.T) {
	roles := append([]cursor.Role{cursor.TextPlain}, cursor.All...)
	for _, size := range cursor.Sizes {
		for _, w := range weather.All {
			for _, role := range roles {
				data, err := Load(size, w, role)
				if err != nil {
					t.Error(err)
					continue
				}
				if moving := bytes.HasPrefix(data, []byte("RIFF")); moving != role.HasWeather() {
					t.Errorf("%d/%s/%s: 움직이는 파일 = %v, 기대한 값 = %v", size, w, role, moving, role.HasWeather())
				}
			}
		}
	}
}

func TestEveryIconExists(t *testing.T) {
	for _, w := range weather.All {
		data, err := Icon(w)
		if err != nil || !bytes.HasPrefix(data, []byte{0, 0, 1, 0}) {
			t.Errorf("%s: 아이콘이 없거나 형식이 달라: %v", w, err)
		}
	}
}
