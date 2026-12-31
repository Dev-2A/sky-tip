package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fyne.io/systray"

	"github.com/Dev-2A/sky-tip/internal/config"
	"github.com/Dev-2A/sky-tip/internal/weather"
	"github.com/Dev-2A/sky-tip/internal/wincursor"
)

const (
	checkEvery   = 30 * time.Minute
	retryAfter   = 2 * time.Minute // 실패했을 때는 조금 빨리 다시 확인
	fetchTimeout = 15 * time.Second
)

// app은 프로그램의 지금 상태. 값은 loop 안에서만 읽고 바꿈.
type app struct {
	cfg     config.Config
	path    string
	actual  weather.Kind // 실제 날씨. 아직 모르면 빈 값
	preview weather.Kind // 미리보기로 고른 날씨. 없으면 빈 값
	paused  bool
	failed  bool // 마지막 확인이 실패했는지
	next    time.Time

	events chan func() // 메뉴 클릭과 날씨 응답이 차례로 들어오는 줄
	quit   chan os.Signal
	menu   menu
}

func newApp(cfg config.Config, path string) *app {
	return &app{
		cfg:    cfg,
		path:   path,
		actual: cfg.LastWeather,
		events: make(chan func(), 16),
		quit:   make(chan os.Signal, 1),
	}
}

// start는 트레이가 준비되면 한 번 불림.
func (a *app) start() {
	signal.Notify(a.quit, os.Interrupt, syscall.SIGTERM)
	a.menu = a.buildMenu()
	go a.loop()
}

// loop는 들어온 일을 하나씩 처리. 한 번에 하나만 해서 상태가 꼬이지 않음.
func (a *app) loop() {
	defer systray.Quit()
	defer wincursor.Restore() // 도중에 문제가 생겨도 커서는 되돌림

	minute := time.NewTicker(time.Minute)
	defer minute.Stop()

	a.refresh()
	a.check()
	for {
		select {
		case <-a.quit:
			return
		case event := <-a.events:
			event()
		case <-minute.C:
			// 절전에서 깨어나도 1분 안에 알아채도록 시계를 직접 봄.
			if time.Now().After(a.next) {
				a.check()
			}
		}
	}
}

// check는 날씨를 뒤에서 가져옴. 기다리는 동안에도 메뉴는 움직임.
func (a *app) check() {
	a.schedule(checkEvery)
	city := weather.FindCity(a.cfg.City)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		kind, err := weather.Fetch(ctx, weather.Endpoint, city)
		a.events <- func() { a.received(city.Name, kind, err) }
	}()
}

// received는 날씨 응답을 받아 커서에 반영함. 실패하면 마지막 날씨를 그대로 둠.
func (a *app) received(city string, kind weather.Kind, err error) {
	if city != a.cfg.City {
		return // 기다리는 사이에 도시를 바꿈
	}
	a.failed = err != nil
	if err != nil {
		log.Println("날씨 확인 실패:", err)
		a.schedule(retryAfter)
	} else {
		log.Printf("%s 날씨: %s", city, kind.Name())
		a.actual = kind
		if a.cfg.LastWeather != kind {
			a.cfg.LastWeather = kind
			a.save()
		}
	}
	a.refresh()
}

// schedule은 다음 확인 시각을 정함. Round(0)은 절전 시간까지 세는 벽시계로 비교하게 함.
func (a *app) schedule(after time.Duration) {
	a.next = time.Now().Round(0).Add(after)
}

func (a *app) save() {
	if err := a.cfg.Save(a.path); err != nil {
		log.Println("설정 저장 실패:", err)
	}
}

// shown은 지금 커서에 보여줄 날씨. 빈 값이면 원래 커서를 씀.
func (a *app) shown() weather.Kind {
	switch {
	case a.paused:
		return ""
	case a.preview != "":
		return a.preview
	default:
		return a.actual
	}
}

// refresh는 지금 상태를 커서와 메뉴에 반영함.
func (a *app) refresh() {
	if err := applyCursors(a.shown(), a.cfg.Size, a.cfg.PlainText); err != nil {
		log.Println("커서 바꾸기 실패:", err)
	}
	a.updateMenu()
}
