// Package config는 설정을 파일에 저장하고 읽음.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

// Config는 껐다 켜도 남아야 하는 값.
type Config struct {
	City        string       `json:"city"`
	Size        int          `json:"size"`
	PlainText   bool         `json:"plainText"`   // 글자 입력 커서에 그림 빼기
	LastWeather weather.Kind `json:"lastWeather"` // 인터넷이 안 될 때 쓸 마지막 날씨
}

// Path는 설정 파일 위치. Windows에서는 %AppData%\sky-tip\config.json이 됨.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sky-tip", "config.json"), nil
}

// Load는 설정을 읽음. 파일이 없거나 값이 이상하면 그 부분은 기본값을 씀.
func Load(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &c)
	} else if errors.Is(err, fs.ErrNotExist) {
		err = nil // 처음 실행한 것이라 오류 아님
	}

	c.City = weather.FindCity(c.City).Name
	if !slices.Contains(cursor.Sizes, c.Size) {
		c.Size = cursor.Sizes[0]
	}
	if !slices.Contains(weather.All, c.LastWeather) {
		c.LastWeather = ""
	}
	return c, err
}

// Save는 설정을 저장. 쓰다가 꺼져도 파일이 깨지지 않게 옆에 쓴 뒤 이름을 바꿈.
func (c Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
