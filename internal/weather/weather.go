// Package weather는 Sky Tip이 구분하는 날씨 10종을 정함. Windows와 상관없는 코두만 둠.
package weather

// Kind는 날씨 종류. 값은 커서파일이 들어가는 폴더 이름으로도 사용.
type Kind string

const (
	Sun         Kind = "sun"
	Night       Kind = "night"
	Partly      Kind = "partly"
	PartlyNight Kind = "partlyn"
	Cloud       Kind = "cloud"
	Fog         Kind = "fog"
	Rain        Kind = "rain"
	Heavy       Kind = "heavy"
	Snow        Kind = "snow"
	Thunder     Kind = "thunder"
)

// All은 메뉴에 보여줄 순서.
var All = []Kind{Sun, Night, Partly, PartlyNight, Cloud, Fog, Rain, Heavy, Snow, Thunder}

var names = map[Kind]string{
	Sun:         "맑음",
	Night:       "맑은 밤",
	Partly:      "구름 조금",
	PartlyNight: "구름 낀 밤",
	Cloud:       "흐림",
	Fog:         "안개",
	Rain:        "약한 비",
	Heavy:       "강한 비",
	Snow:        "눈",
	Thunder:     "천둥번개",
}

// Name은 화면에 보여줄 한국어 이름.
func (k Kind) Name() string { return names[k] }

// IsNight는 밤 색을 쓰는 날씨인지 알려줌.
func (k Kind) IsNight() bool { return k == Night || k == PartlyNight }
