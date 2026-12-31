package weather

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFromCode(t *testing.T) {
	tests := []struct {
		code int
		day  bool
		want Kind
	}{
		{0, true, Sun}, {1, false, Night}, {2, true, Partly}, {2, false, PartlyNight},
		{3, false, Cloud}, {48, true, Fog}, {63, true, Rain}, {65, true, Heavy},
		{82, false, Heavy}, {77, true, Snow}, {86, false, Snow}, {95, true, Thunder}, {99, false, Thunder},
	}
	for _, tt := range tests {
		got, err := FromCode(tt.code, tt.day)
		if err != nil || got != tt.want {
			t.Errorf("FromCode(%d, %v) = %q, %v, 기대한 값 = %q", tt.code, tt.day, got, err, tt.want)
		}
	}
	if _, err := FromCode(12, true); err == nil {
		t.Error("모르는 코드인데 오류가 없어")
	}
}

func TestFetch(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   Kind // 빈 값이면 오류가 나야 한다
	}{
		{"정상", 200, `{"current":{"weather_code":61,"is_day":1}}`, Rain},
		{"맑은 밤", 200, `{"current":{"weather_code":0,"is_day":0}}`, Night},
		{"서버 오류", 500, `{}`, ""},
		{"빠진 값", 200, `{"current":{"is_day":1}}`, ""},
		{"JSON이 아님", 200, `<html>`, ""},
	}
	for _, tt := range tests {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.URL.RawQuery; got != "current=weather_code%2Cis_day&latitude=37.57&longitude=126.98" {
				t.Errorf("%s: 서버에 보낸 값이 달라: %s", tt.name, got)
			}
			w.WriteHeader(tt.status)
			fmt.Fprint(w, tt.body)
		}))
		got, err := Fetch(context.Background(), server.URL, FindCity("서울"))
		server.Close()
		if got != tt.want || (err != nil) != (tt.want == "") {
			t.Errorf("%s: %q, %v, 기대한 값 = %q", tt.name, got, err, tt.want)
		}
	}
}

func TestCities(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Cities {
		if seen[c.Name] {
			t.Errorf("%s가 두 번 있어", c.Name)
		}
		seen[c.Name] = true
		if c.Latitude < 33 || c.Latitude > 39 || c.Longitude < 124 || c.Longitude > 132 {
			t.Errorf("%s의 좌표가 우리나라 밖이야: %v, %v", c.Name, c.Latitude, c.Longitude)
		}
	}
	if FindCity("없는 도시").Name != "서울" {
		t.Error("모르는 도시는 서울이 되어야 해")
	}
}
