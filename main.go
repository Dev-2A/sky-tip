// Sky Tip은 바깥 날씨에 따라 마우스 커서를 바꿈.
package main

import (
	"flag"
	"fmt"
	"image"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Dev-2A/sky-tip/internal/art"
	"github.com/Dev-2A/sky-tip/internal/curfile"
	"github.com/Dev-2A/sky-tip/internal/wincursor"
)

func main() {
	restore := flag.Bool("restore", false, "원래 커서로 되돌리고 끝내기")
	size := flag.Int("size", 32, "커서 크기(픽셀)")
	seconds := flag.Int("seconds", 30, "몇 초 뒤에 되돌릴지")
	flag.Parse()

	var err error
	if *restore {
		err = restoreCursor()
	} else {
		err = tryCursor(*size, time.Duration(*seconds)*time.Second)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func restoreCursor() error {
	if err := wincursor.Restore(); err != nil {
		return err
	}
	fmt.Println("원래 커서로 되돌렸어 💙")
	return nil
}

// tryCursor는 기본 커서를 잠깐 바꿨다가 되돌림.
func tryCursor(size int, wait time.Duration) (err error) {
	if size < 16 || size > 256 {
		return fmt.Errorf("커서 크기는 16에서 256 사이여야 해: %d", size)
	}

	fmt.Printf("화면 배율 %d%%, 마우스 포인터 크기 %d, 커서 그림 %d픽셀\n",
		wincursor.DisplayScale(), wincursor.PointerSize(), size)

	// 체험판의 클릭 지점 (1, 1)을 커서 크기에 맞춤.
	hot := int(math.Round(float64(size) / art.ViewBox))
	cur, err := curfile.Encode(art.Render(art.SunnyArrow(), size), image.Pt(hot, hot))
	if err != nil {
		return err
	}

	// 바꾸기 전에 Ctrl+C를 받을 준비부터 해 둠.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	if err := wincursor.Set(wincursor.Arrow, cur); err != nil {
		return nil
	}
	// 이 아래에서 어떻게 끝나든 마지막에 꼭 되돌림.
	defer func() {
		if restoreErr := restoreCursor(); restoreErr != nil {
			err = restoreErr
		}
	}()

	fmt.Printf("기본 커서에 해가 떴어 ☀️ %v 뒤에 되돌릴게. 먼저 끝내려면 Ctrl+C\n", wait)

	select {
	case <-stop:
	case <-time.After(wait):
	}
	return nil
}
