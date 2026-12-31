// Package wincursor는 Windows의 마우스 커서를 바꾸고 되돌림.
// 파일 이름이 _windows.go로 끝나서 Windows에서만 빌드됨.
package wincursor

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	imageCursor   = 2      // IMAGE_CURSOR
	loadFromFile  = 0x0010 // LR_LOADFROMFILE
	spiSetCursors = 0x0057 // SPI_SETCURSORS
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	loadImage            = user32.NewProc("LoadImageW")
	destroyCursor        = user32.NewProc("DestroyCursor")
	setSystemCursor      = user32.NewProc("SetSystemCursor")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
)

// Set은 .cur나 .ani 내용으로 커서 하나를 바꿈. 원래 커서 파일과 레지스트리는 건드리지 않음.
// id는 Windows가 정해 둔 커서 번호, size는 커서 크기(픽셀).
func Set(id uint32, data []byte, size int) error {
	// Windows가 파일에서 읽게 하려고 임시 폴더에 잠깐 저장.
	dir, err := os.MkdirTemp("", "sky-tip-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	name := "cursor.cur"
	if bytes.HasPrefix(data, []byte("RIFF")) { // 움직이는 커서
		name = "cursor.ani"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	handle, _, callErr := loadImage.Call(0, uintptr(unsafe.Pointer(pathPtr)), imageCursor,
		uintptr(size), uintptr(size), loadFromFile)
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
