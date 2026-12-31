package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Dev-2A/sky-tip/internal/weather"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sky-tip", "config.json")

	got, err := Load(path)
	if want := (Config{City: "서울", Size: 32}); err != nil || got != want {
		t.Errorf("처음 실행 = %+v, %v, 기대한 값 = %+v", got, err, want)
	}

	want := Config{City: "부산", Size: 48, PlainText: true, LastWeather: weather.Snow}
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err != nil || got != want {
		t.Errorf("다시 읽은 값 = %+v, %v, 기대한 값 = %+v", got, err, want)
	}
}

func TestLoadFixesBadValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	want := Config{City: "서울", Size: 32}

	os.WriteFile(path, []byte(`{"city":"달","size":7,"lastWeather":"황사"}`), 0o600)
	if got, err := Load(path); err != nil || got != want {
		t.Errorf("이상한 값 = %+v, %v, 기대한 값 = %+v", got, err, want)
	}

	os.WriteFile(path, []byte(`{깨짐`), 0o600)
	if got, err := Load(path); err == nil || got != want {
		t.Errorf("깨진 파일 = %+v, %v, 오류와 함께 기본값이 나와야 해", got, err)
	}
}
