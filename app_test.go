package main

import (
	"testing"

	"github.com/Dev-2A/sky-tip/internal/config"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

func TestShownAndStatus(t *testing.T) {
	tests := []struct {
		name  string
		app   app
		shown weather.Kind
		text  string
	}{
		{"확인 중", app{}, "", "서울 · 확인 중"},
		{"첫 확인 실패", app{failed: true}, "", "서울 · 날씨를 가져오지 못했어"},
		{"실제 날씨", app{actual: weather.Rain}, weather.Rain, "서울 · 약한 비"},
		{"인터넷 안 됨", app{actual: weather.Rain, failed: true}, weather.Rain, "서울 · 약한 비 (인터넷 안 됨, 마지막 날씨)"},
		{"미리보기", app{actual: weather.Rain, preview: weather.Snow}, weather.Snow, "서울 · 약한 비 · 미리보기: 눈"},
		{"꺼 둠", app{actual: weather.Rain, preview: weather.Snow, paused: true}, "", "서울 · 약한 비 · 꺼 둠"},
	}
	for _, tt := range tests {
		tt.app.cfg = config.Config{City: "서울"}
		if got := tt.app.shown(); got != tt.shown {
			t.Errorf("%s: 보여줄 날씨 = %q, 기대한 값 = %q", tt.name, got, tt.shown)
		}
		if got := tt.app.statusText(); got != tt.text {
			t.Errorf("%s: %q, 기대한 값 = %q", tt.name, got, tt.text)
		}
	}
}
