// Package wincursor는 Windows의 마우스 커서를 바꾸고 되돌린다.
// 파일 이름이 _windows.go로 끝나서 Windows에서만 빌드된다.
package wincursor

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// ID는 Windows가 정해 둔 커서 번호.
type ID uint32

// Arrow는 기본 화살표 커서. (OCR_NORMAL)
const Arrow ID = 32512

const (
	imageCursor    = 2           // IMAGE_CURSOR
	loadFromFile   = 0x0010      // LR_LOADFROMFILE
	spiSetCursors  = 0x0057      // SPI_SETCURSORS
	perMonitorV2   = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	defaultDPI     = 96
	defaultPointer = 32
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	loadImage            = user32.NewProc("LoadImageW")
	destroyCursor        = user32.NewProc("DestroyCursor")
	setSystemCursor      = user32.NewProc("SetSystemCursor")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
	setDPIContext        = user32.NewProc("SetProcessDpiAwarenessContext")
	getDPIForSystem      = user32.NewProc("GetDpiForSystem")
)

// Set은 .cur 내용으로 커서 하나를 바꿈. 원래 커서 파일과 레지스트리는 건드리지 않음.
func Set(id ID, cur []byte) error {
	// Windows가 파일에서 읽게 하려고 임시 폴더에 잠깐 저장.
	dir, err := os.MkdirTemp("", "sky-tip-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "cursor.cur")
	if err := os.WriteFile(path, cur, 0o600); err != nil {
		return err
	}
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	handle, _, callErr := loadImage.Call(0, uintptr(unsafe.Pointer(pathPtr)), imageCursor, 0, 0, loadFromFile)
	if handle == 0 {
		return fmt.Errorf("커서 불러오기 실패: %w", callErr)
	}

	// 성공하면 handle은 Windows가 없앰. 그래서 바꿀 때마다 새로 불러와야 함.
	ok, _, callErr := setSystemCursor.Call(handle, uintptr(id))
	if ok == 0 {
		destroyCursor.Call(handle)
		return fmt.Errorf("커서 바꾸기 실패: %w", callErr)
	}
	return nil
}

// Restore는 Windows가 설정에 적힌 원래 커서를 전부 다시 읽게 함.
func Restore() error {
	ok, _, callErr := systemParametersInfo.Call(spiSetCursors, 0, 0, 0)
	if ok == 0 {
		return fmt.Errorf("커서 되돌리기 실패: %w", callErr)
	}
	return nil
}

// DisplayScale은 주 모니터의 배율(%).
func DisplayScale() int {
	if setDPIContext.Find() != nil || getDPIForSystem.Find() != nil {
		return 100 // 오래된 Windows에는 이 기능이 없음
	}
	setDPIContext.Call(perMonitorV2)
	dpi, _, _ := getDPIForSystem.Call()
	return int(dpi) * 100 / defaultDPI
}

// PointerSize는 Windows 설정의 마우스 포인터 크기. 기본 32. 레지스트리는 읽기만 함.
func PointerSize() int {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Cursors`, registry.QUERY_VALUE)
	if err != nil {
		return defaultPointer
	}
	defer key.Close()

	size, _, err := key.GetIntegerValue("CursorBaseSize")
	if err != nil {
		return defaultPointer
	}
	return int(size)
}
