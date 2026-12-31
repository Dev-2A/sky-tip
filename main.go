// Sky Tip은 바깥 날씨에 따라 마우스 커서를 바꾼다.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/Dev-2A/sky-tip/internal/assets"
	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
	"github.com/Dev-2A/sky-tip/internal/wincursor"
)

func main() {
	restore := flag.Bool("restore", false, "원래 커서로 되돌리고 끝내기")
	kind := flag.String("weather", "sun", "보여줄 날씨 (all이면 10종을 차례로)")
	size := flag.Int("size", 32, "커서 크기(픽셀): 32 또는 48")
	seconds := flag.Int("seconds", 30, "날씨 하나를 보여줄 시간(초)")
	flag.Parse()

	var err error
	if *restore {
		err = restoreCursors()
	} else {
		err = preview(*kind, *size, time.Duration(*seconds)*time.Second)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func restoreCursors() error {
	if err := wincursor.Restore(); err != nil {
		return err
	}
	fmt.Println("원래 커서로 되돌렸어 💙")
	return nil
}

// preview는 고른 날씨의 커서를 잠깐 보여주고 되돌린다.
func preview(kind string, size int, wait time.Duration) (err error) {
	kinds := weather.All
	if kind != "all" {
		kinds = []weather.Kind{weather.Kind(kind)}
	}
	if !slices.Contains(weather.All, kinds[0]) {
		return fmt.Errorf("%q 날씨는 없어. 쓸 수 있는 값: all %v", kind, weather.All)
	}
	if !slices.Contains(cursor.Sizes, size) {
		return fmt.Errorf("커서 크기는 %v 중에서 골라 줘: %d", cursor.Sizes, size)
	}

	// 바꾸기 전에 Ctrl+C를 받을 준비부터 해 둔다.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// 이 아래에서 어떻게 끝나든 마지막에 꼭 되돌린다.
	defer func() {
		if restoreErr := restoreCursors(); restoreErr != nil && err == nil {
			err = restoreErr
		}
	}()

	fmt.Printf("날씨마다 %v씩 보여줄게. 먼저 끝내려면 Ctrl+C\n", wait)
	for _, w := range kinds {
		if err := apply(w, size); err != nil {
			return err
		}
		fmt.Printf("지금 커서: %s (%s)\n", w.Name(), w)

		select {
		case <-stop:
			return nil
		case <-time.After(wait):
		}
	}
	return nil
}

// apply는 커서 13종을 모두 이 날씨로 바꾼다.
func apply(w weather.Kind, size int) error {
	for _, role := range cursor.All {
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
