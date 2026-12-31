// Package autostart는 PC를 켤 때 Sky Tip이 저절로 켜지게 함.
package autostart

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const valueName = "Sky Tip"

// runKey에 적힌 프로그램은 로그인할 때 Windows가 켜줌.
var runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// Available은 자동 실행을 켤 수 있는지 알려줌.
// "go run"은 exe를 임시 폴더에 만들었다가 지우므로 등록해도 소용 없음.
func Available() bool {
	path, err := os.Executable()
	return err == nil && !strings.Contains(path, "go-build")
}

// Enabled는 자동 실행이 등록되어 있는지 봄.
func Enabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	_, _, err = key.GetStringValue(valueName)
	return err == nil
}

// Set은 지금 실행 중인 exe를 자동 실행에 등록하거나 뺌.
func Set(on bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if !on {
		if err := key.DeleteValue(valueName); !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil // 이미 없으면 뺀 것과 같음
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	return key.SetStringValue(valueName, `"`+path+`"`) // 경로에 띄어쓰기가 있어도 되게 따옴표로 감쌈
}
