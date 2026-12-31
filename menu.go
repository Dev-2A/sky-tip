package main

import (
	"fmt"
	"log"
	"os"

	"fyne.io/systray"

	"github.com/Dev-2A/sky-tip/internal/assets"
	"github.com/Dev-2A/sky-tip/internal/autostart"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

// menu는 나중에 글자나 체크 표시를 바꿀 메뉴들.
type menu struct {
	status, live, plain, pause, autostart *systray.MenuItem

	previews map[weather.Kind]*systray.MenuItem
	cities   map[string]*systray.MenuItem
	sizes    map[int]*systray.MenuItem
}

func (a *app) buildMenu() menu {
	m := menu{
		previews: map[weather.Kind]*systray.MenuItem{},
		cities:   map[string]*systray.MenuItem{},
		sizes:    map[int]*systray.MenuItem{},
	}

	m.status = systray.AddMenuItem("날씨 확인 중", "")
	m.status.Disable()
	systray.AddSeparator()

	preview := systray.AddMenuItem("날씨 미리보기", "")
	m.live = preview.AddSubMenuItemCheckbox("실제 날씨", "", true)
	a.onClick(m.live, func() { a.preview = ""; a.refresh() })
	preview.AddSeparator()
	for _, w := range weather.All {
		m.previews[w] = preview.AddSubMenuItemCheckbox(w.Name(), "", false)
		a.onClick(m.previews[w], func() { a.preview, a.paused = w, false; a.refresh() })
	}

	city := systray.AddMenuItem("도시", "")
	for _, c := range weather.Cities {
		m.cities[c.Name] = city.AddSubMenuItemCheckbox(c.Name, "", false)
		a.onClick(m.cities[c.Name], func() { a.changeCity(c.Name) })
	}

	size := systray.AddMenuItem("커서 크기", "")
	m.sizes[32] = size.AddSubMenuItemCheckbox("기본", "", false)
	m.sizes[48] = size.AddSubMenuItemCheckbox("조금 크게", "", false)
	for pixels, item := range m.sizes {
		a.onClick(item, func() { a.cfg.Size = pixels; a.save(); a.refresh() })
	}

	m.plain = systray.AddMenuItemCheckbox("글자 입력 커서에 그림 빼기", "", false)
	a.onClick(m.plain, func() { a.cfg.PlainText = !a.cfg.PlainText; a.save(); a.refresh() })
	m.pause = systray.AddMenuItemCheckbox("잠깐 끄기", "", false)
	a.onClick(m.pause, func() { a.paused = !a.paused; a.refresh() })
	m.autostart = systray.AddMenuItemCheckbox("PC 켤 때 자동 실행", "", false)
	a.onClick(m.autostart, a.toggleAutostart)
	if !autostart.Available() {
		m.autostart.Disable()
	}
	systray.AddSeparator()

	credit := systray.AddMenuItem("날씨 데이터: Open-Meteo.com", "")
	a.onClick(credit, func() {
		if err := openURL("https://open-meteo.com/"); err != nil {
			log.Println("브라우저 열기 실패:", err)
		}
	})
	exit := systray.AddMenuItem("종료", "")
	a.onClick(exit, func() { a.quit <- os.Interrupt })
	return m
}

// onClick은 메뉴를 누르면 할 일을 loop의 줄에 세움.
func (a *app) onClick(item *systray.MenuItem, do func()) {
	go func() {
		for range item.ClickedCh {
			a.events <- do
		}
	}()
}

func (a *app) changeCity(name string) {
	if name == a.cfg.City {
		return
	}
	// 앞 도시의 날씨를 새 도시의 날씨로 착각하지 않게 비움.
	a.cfg.City, a.cfg.LastWeather, a.actual, a.failed = name, "", "", false
	a.save()
	a.updateMenu() // 커서는 새 날씨가 올 때까지 그대로 둠
	a.check()
}

func (a *app) toggleAutostart() {
	if err := autostart.Set(!autostart.Enabled()); err != nil {
		showError(fmt.Errorf("자동 실행을 바꾸지 못했어: %w", err))
	}
	a.updateMenu()
}

// statusText는 메뉴 맨 위에 보여줄 한 줄.
func (a *app) statusText() string {
	text := a.cfg.City + " · " + a.actual.Name()
	switch {
	case a.actual == "" && a.failed:
		text = a.cfg.City + " · 날씨를 가져오지 못했어"
	case a.actual == "":
		text = a.cfg.City + " · 확인 중"
	case a.failed:
		text += " (인터넷 안 됨, 마지막 날씨)"
	}
	if a.paused {
		text += " · 꺼 둠"
	} else if a.preview != "" {
		text += " · 미리보기: " + a.preview.Name()
	}
	return text
}

func (a *app) updateMenu() {
	a.menu.status.SetTitle(a.statusText())
	systray.SetTooltip("Sky Tip\n" + a.statusText())

	icon := a.shown()
	if icon == "" {
		icon = a.actual // 꺼 뒀을 때도 아이콘은 실제 날씨를 보여줌
	}
	if icon == "" {
		icon = weather.Cloud
	}
	if data, err := assets.Icon(icon); err != nil {
		log.Println("아이콘 읽기 실패:", err)
	} else {
		systray.SetIcon(data)
	}

	check(a.menu.live, a.preview == "")
	check(a.menu.plain, a.cfg.PlainText)
	check(a.menu.pause, a.paused)
	check(a.menu.autostart, autostart.Enabled())
	for w, item := range a.menu.previews {
		check(item, w == a.preview)
	}
	for name, item := range a.menu.cities {
		check(item, name == a.cfg.City)
	}
	for pixels, item := range a.menu.sizes {
		check(item, pixels == a.cfg.Size)
	}
}

func check(item *systray.MenuItem, on bool) {
	if on == item.Checked() {
		return
	}
	if on {
		item.Check()
	} else {
		item.Uncheck()
	}
}
