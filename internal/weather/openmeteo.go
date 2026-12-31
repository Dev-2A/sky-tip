package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Endpoint는 Open-Meteo의 날씨 주소.
const Endpoint = "https://api.open-meteo.com/v1/forecast"

// Fetch는 도시의 지금 날씨를 가져옴. 서버에는 도시의 좌표만 보냄.
func Fetch(ctx context.Context, endpoint string, city City) (Kind, error) {
	query := url.Values{}
	query.Set("latitude", fmt.Sprint(city.Latitude))
	query.Set("longitude", fmt.Sprint(city.Longitude))
	query.Set("current", "weather_code,is_day")

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("날씨 서버 응답: %s", response.Status)
	}

	var body struct {
		Current struct {
			Code  *int `json:"weather_code"` // 포인터라서 값이 없으면 nil이 됨
			IsDay *int `json:"is_day"`
		} `json:"current"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("날씨 응답을 읽지 못했어: %w", err)
	}
	if body.Current.Code == nil || body.Current.IsDay == nil {
		return "", fmt.Errorf("날씨 응답에 필요한 값이 없어")
	}
	return FromCode(*body.Current.Code, *body.Current.IsDay == 1)
}

// FromCode는 Open-Meteo의 날씨 코드를 10종 중 하나로 바꿈.
func FromCode(code int, day bool) (Kind, error) {
	switch code {
	case 0, 1: // 맑음, 대체로 맑음
		if day {
			return Sun, nil
		}
		return Night, nil
	case 2: // 구름 조금
		if day {
			return Partly, nil
		}
		return PartlyNight, nil
	case 3: // 흐림
		return Cloud, nil
	case 45, 48: // 안개, 서리 안개
		return Fog, nil
	case 51, 53, 55, 56, 57, 61, 63, 66, 80, 81: // 이슬비, 약하거나 보통인 비, 어는 비, 소나기
		return Rain, nil
	case 65, 67, 82: // 강한 비, 강한 어는 비, 매우 강한 소나기
		return Heavy, nil
	case 71, 73, 75, 77, 85, 86: // 눈, 싸락눈, 소낙눈
		return Snow, nil
	case 95, 96, 97, 99: // 천둥번개, 우박을 동반한 천둥번개
		return Thunder, nil
	}
	return "", fmt.Errorf("모르는 날씨 코드: %d", code)
}
