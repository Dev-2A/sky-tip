// Sky Tip은 바깥 날씨에 따라 마우스 커서를 바꾼다.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"fyne.io/systray"

	"github.com/Dev-2A/sky-tip/internal/assets"
	"github.com/Dev-2A/sky-tip/internal/autostart"
	"github.com/Dev-2A/sky-tip/internal/config"
	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
	"github.com/Dev-2A/sky-tip/internal/wincursor"
)

func main() {
	restore := flag.Bool("restore", false, "원래 커서로 되돌리고 끝내기")
	flag.Parse()

	var err error
	if *restore {
		err = wincursor.Restore()
	} else {
		err = run()
	}
	if err != nil {
		showError(err)
		os.Exit(1)
	}
	fmt.Println("원래 커서로 되돌렸어 💙")
}

func run() error {
	if err := claimSingleInstance(); err != nil {
		return err
	}
	path, err := config.Path()
	if err != nil {
		return err
	}
	cfg, err := config.Load(path)
	if err != nil {
		log.Println("설정을 읽지 못해서 기본값을 써:", err)
	}

	// exe를 다른 폴더로 옮겼을 수 있으니 자동 실행에 적힌 위치를 새로 적는다.
	if autostart.Available() && autostart.Enabled() {
		if err := autostart.Set(true); err != nil {
			log.Println("자동 실행 위치를 고치지 못했어:", err)
		}
	}

	a := newApp(cfg, path)
	systray.Run(a.start, nil) // 종료를 누를 때까지 여기서 기다린다
	return wincursor.Restore()
}

// applyCursors는 커서 13종을 모두 이 날씨로 바꾼다. 날씨가 빈 값이면 원래 커서로 되돌린다.
func applyCursors(w weather.Kind, size int, plainText bool) error {
	if w == "" {
		return wincursor.Restore()
	}
	for _, role := range cursor.All {
		if role == cursor.Text && plainText {
			role = cursor.TextPlain
		}
		data, err := assets.Load(size, w, role)
		if err != nil {
			return err
		}
		if err := wincursor.Set(role.ID(), data, size); err != nil {
			return fmt.Errorf("%s: %w", role, err)
		}
	}
	return nil
}
