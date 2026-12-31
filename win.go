package main

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// claimSingleInstance는 Sky Tip이 두 개 켜져서 커서를 서로 바꾸는 일을 막음.
// 이름표(mutex)는 프로그램이 끝나면 Windows가 알아서 치움.
func claimSingleInstance() error {
	name, err := windows.UTF16PtrFromString("sky-tip-single-instance")
	if err != nil {
		return err
	}
	_, err = windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return errors.New("Sky Tip이 이미 켜져 있어. 작업 표시줄 오른쪽의 트레이 아이콘을 확인해 줘")
	}
	return err
}

// openURL은 기본 브라우저로 주소를 엶.
func openURL(address string) error {
	target, err := windows.UTF16PtrFromString(address)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL)
}

// showError는 오류를 창으로 보여준다. exe로 켜면 터미널이 없어서 글자만 찍으면 아무도 못 본다.
func showError(message error) {
	fmt.Fprintln(os.Stderr, "오류:", message)
	text, err := windows.UTF16PtrFromString(message.Error())
	if err != nil {
		return
	}
	title, err := windows.UTF16PtrFromString("Sky Tip")
	if err != nil {
		return
	}
	windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONWARNING)
}
