// Package cursor는 바꿀 커서 13종을 정함.
package cursor

// Role은 커서가 쓰이는 상황. 값은 커서 파일 이름으로도 사용.
type Role string

const (
	Arrow Role = "arrow"
	Text  Role = "text"
	Hand  Role = "hand"
	Wait  Role = "wait"
	Busy  Role = "busy"
	Move  Role = "move"
	EW    Role = "ew"
	NS    Role = "ns"
	NWSE  Role = "nwse"
	NESW  Role = "nesw"
	Cross Role = "cross"
	Up    Role = "up"
	No    Role = "no"

	// TextPlain은 날씨 그림을 뺀 글자 입력 커서. 메뉴에서 고르면 Text 대신 사용.
	TextPlain Role = "text-plain"
)

// All은 Windows에서 바꿀 커서 13종.
var All = []Role{Arrow, Text, Hand, Wait, Busy, Move, EW, NS, NWSE, NESW, Cross, Up, No}

// ids는 Windows가 정해 둔 커서 번호(OCR_ 상수).
var ids = map[Role]uint32{
	Arrow:     32512,
	Text:      32513,
	TextPlain: 32513,
	Wait:      32514,
	Cross:     32515,
	Up:        32516,
	NWSE:      32642,
	NESW:      32643,
	EW:        32644,
	NS:        32645,
	Move:      32646,
	No:        32648,
	Hand:      32649,
	Busy:      32650,
}

// ID는 Windows 커서 번호.
func (r Role) ID() uint32 { return ids[r] }

// HasWeather는 날씨 그림이 붙는(움직이는) 커서인지 알려줌.
func (r Role) HasWeather() bool {
	switch r {
	case Arrow, Text, Hand, Wait, Busy:
		return true
	}
	return false
}
