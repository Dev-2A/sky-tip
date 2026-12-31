// gencursors는 커서 파일을 전부 새로 만듦. 그림을 고친 뒤 프로젝트 폴더에서 실행.
//
//	go run ./cmd/gencursors
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	"github.com/Dev-2A/sky-tip/internal/art"
	"github.com/Dev-2A/sky-tip/internal/curfile"
	"github.com/Dev-2A/sky-tip/internal/cursor"
	"github.com/Dev-2A/sky-tip/internal/weather"
)

const (
	outputDir   = "internal/assets/files"
	previewPath = "docs/cursors.png"
	frameTicks  = 19 // 한 장을 약 0.32초 보여줌 (19/60초)
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run() error {
	if _, err := os.Stat("go.mod"); err != nil {
		return fmt.Errorf("go.mod가 있는 프로젝트 폴더에서 실행해 줘")
	}

	count := 0
	roles := append([]cursor.Role{cursor.TextPlain}, cursor.All...)
	for _, size := range cursor.Sizes {
		for _, w := range weather.All {
			for _, role := range roles {
				data, err := build(size, w, role)
				if err != nil {
					return fmt.Errorf("%s %s: %w", w, role, err)
				}
				path := filepath.Join(outputDir, filepath.FromSlash(cursor.Path(size, w, role)))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(path, data, 0o644); err != nil {
					return err
				}
				count++
			}
		}
	}

	if err := writePreview(); err != nil {
		return err
	}
	fmt.Printf("커서 파일 %d개를 만들었어: %s\n", count, outputDir)
	fmt.Printf("한눈에 보기: %s\n", previewPath)
	return nil
}

// build는 커서 파일 하나의 내용을 만듦.
func build(size int, w weather.Kind, role cursor.Role) ([]byte, error) {
	count := 1
	if role.HasWeather() {
		count = art.Frames
	}

	var frames [][]byte
	for frame := range count {
		img := art.Render(art.Cursor(w, role, frame), size)
		cur, err := curfile.Encode(img, art.Hotspot(role, size))
		if err != nil {
			return nil, err
		}
		frames = append(frames, cur)
	}

	if count == 1 {
		return frames[0], nil
	}
	return curfile.EncodeAni(frames, frameTicks), nil
}

// writePreview는 날씨(줄)와 커서(칸)를 한 장에 모음.
func writePreview() error {
	const size, cell = 64, 80
	sheet := image.NewNRGBA(image.Rect(0, 0, cell*len(cursor.All), cell*len(weather.All)))

	for row, w := range weather.All {
		background := color.NRGBA{R: 0xe3, G: 0xef, B: 0xfb, A: 0xff}
		if w.IsNight() {
			background = color.NRGBA{R: 0x3c, G: 0x4a, B: 0x8a, A: 0xff}
		}
		for column, role := range cursor.All {
			area := image.Rect(0, 0, cell, cell).Add(image.Pt(column*cell, row*cell))
			draw.Draw(sheet, area, image.NewUniform(background), image.Point{}, draw.Src)
			img := art.Render(art.Cursor(w, role, 1), size)
			draw.Draw(sheet, area.Inset((cell-size)/2), img, image.Point{}, draw.Over)
		}
	}

	if err := os.MkdirAll(filepath.Dir(previewPath), 0o755); err != nil {
		return err
	}
	file, err := os.Create(previewPath)
	if err != nil {
		return err
	}
	if err := png.Encode(file, sheet); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
