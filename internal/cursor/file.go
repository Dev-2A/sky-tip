package cursor

import (
	"fmt"

	"github.com/Dev-2A/sky-tip/internal/weather"
)

// Sizes는 만들어 둘 커서 크기(픽셀).
var Sizes = []int{32, 48}

// Path는 커서 파일의 위치. 예: 32/rain/arrow.ani
// 날씨 그림이 붙은 커서는 움직이는 .ani, 나머지는 멈춰 있는 .cur
func Path(size int, w weather.Kind, r Role) string {
	extension := "cur"
	if r.HasWeather() {
		extension = "ani"
	}
	return fmt.Sprintf("%d/%s/%s.%s", size, w, r, extension)
}

// IconPath는 작업 표시줄 트레이 아이콘의 위치.
func IconPath(w weather.Kind) string { return fmt.Sprintf("icon/%s.ico", w) }
