package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func preferenceFile(key string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, name, key)
}

func readPreference(key string) string {
	data, _ := os.ReadFile(preferenceFile(key))
	return strings.TrimSpace(string(data))
}

func storePreference(key, value string) {
	path := preferenceFile(key)
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		log.Print(err)
		return
	}
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		log.Print(err)
	}
}

func readAppearance() mygo.ThemeSource {
	mode := mygo.ThemeSource(readPreference("appearance"))
	if mode == mygo.ThemeDark || mode == mygo.ThemeLight {
		return mode
	}
	return mygo.ThemeSystem
}

func readFamily() string {
	family := readPreference("font")
	if family != "" && family != defaultFamily {
		for _, f := range ui.FontFamilies() {
			if f.Name == family {
				return family
			}
		}
	}
	return defaultFamily
}

// Keep the common programming fonts near the top. Other installed families
// are still searchable even if Core Text doesn't mark them as monospaced.
func fontChoices() []string {
	choices := []string{defaultFamily}
	var others []string
	for _, f := range ui.FontFamilies() {
		if f.Name == defaultFamily {
			continue
		}
		if f.Monospaced || strings.Contains(strings.ToLower(f.Name), "mono") {
			choices = append(choices, f.Name)
		} else {
			others = append(others, f.Name)
		}
	}
	return append(choices, others...)
}

func readFontSize() float32 {
	raw := readPreference("font-size")
	if raw == "" {
		return defaultFontSize
	}
	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return defaultFontSize
	}
	return clampFontSize(float32(v))
}

func (a *application) currentFontSize() float32 {
	if a.fontSize == 0 {
		return defaultFontSize
	}
	return clampFontSize(a.fontSize)
}

func (a *application) applyFont() {
	font := editorFontWithSize(a.family, a.currentFontSize())
	for w, s := range a.windows {
		s.page.edit.Font = font
		w.Invalidate()
	}
	if a.settings != nil {
		a.settings.Invalidate()
	}
}

func (a *application) changeFont(family string) {
	a.family = family
	a.applyFont()
	storePreference("font", family)
}

func (a *application) changeFontSize(size float32) {
	a.fontSize = clampFontSize(size)
	a.applyFont()
	storePreference("font-size", strconv.FormatFloat(float64(a.fontSize), 'f', -1, 32))
}

func (a *application) showSettings() {
	if a.settings != nil {
		a.settings.Focus()
		return
	}
	choices := fontChoices()
	a.settings = mygo.NewWindow(mygo.WindowOptions{
		Title: "设置", Width: 420, Height: 272, UseContentSize: true,
		BackgroundColor:   "light-dark(#f5f3ec, #232629)",
		DisableResize:     true,
		DisableMaximize:   true,
		DisableMinimize:   true,
		DisableFullScreen: true,
		Content:           ui.View(func(c *ui.Context) { a.drawSettings(c, choices) }),
	})
	a.settings.OnClosed(func() { a.settings = nil })
}

func (a *application) drawSettings(c *ui.Context, choices []string) {
	dark := c.Theme().Dark
	c.SetTheme(appTheme(dark))
	pal := colors(dark)
	size := a.currentFontSize()
	ui.Column(c).Fill().Padding(20, 24).Gap(14).Background(pal.chrome).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, "编辑字体").FontSize(13).TextColor(pal.ink).Width(56).Shrink(0)
			family := a.family
			if ui.Combobox(c.Key("font"), &family, choices).Label("编辑字体").Background(pal.paper).Grow(1).MinWidth(0).Changed() {
				a.changeFont(family)
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, "字体大小").FontSize(13).TextColor(pal.ink).Width(56).Shrink(0)
			ui.Row(c).AlignItems(ui.Center).Background(pal.paper).Border(1, c.Theme().Border).Radius(6).Clip().Children(func() {
				if stepButton(c.Key("size-down"), pal, "−", "缩小字号", size <= minFontSize) {
					a.changeFontSize(size - 1)
				}
				ui.Box(c).Width(1).Height(16).Background(pal.divider)
				ui.Text(c, fmt.Sprintf("%.0f pt", size)).FontSize(12.5).FontWeight(500).TextColor(pal.ink).
					Width(52).TextAlign(ui.Center).SingleLine()
				ui.Box(c).Width(1).Height(16).Background(pal.divider)
				if stepButton(c.Key("size-up"), pal, "+", "放大字号", size >= maxFontSize) {
					a.changeFontSize(size + 1)
				}
			})
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("默认 %.0f pt", defaultFontSize)).FontSize(12).TextColor(pal.muted)
		})
		font := editorFontWithSize(a.family, size)
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Justify(ui.Center).Padding(10, 16).
			Background(pal.paper).Border(1, pal.divider).Radius(8).Clip().Children(func() {
			for _, sample := range []string{"中文对齐  |  你好，Tacode", "ABCDEFGH  |  0O 1Il  { } [ ]"} {
				ui.Text(c, sample).Font(font.Family).FontSize(font.Size).FontFeatures(font.Features).
					LineHeight(1.65).SingleLine().TextColor(pal.ink)
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			aligned := doubleWidth(font)
			hint, dot := "中英文宽度未按 2∶1 对齐", pal.warnInk
			if aligned {
				hint, dot = "1 个汉字与 2 个英文字母等宽", pal.accent
			}
			ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
			ui.Text(c, hint).FontSize(12).TextColor(pal.muted).Grow(1)
			isDefault := a.family == defaultFamily && size == defaultFontSize
			if ui.Button(c.Key("reset"), "恢复默认").Disabled(isDefault).Clicked() {
				a.changeFont(defaultFamily)
				a.changeFontSize(defaultFontSize)
			}
		})
	})
}

func stepButton(c *ui.Context, pal palette, symbol, label string, disabled bool) bool {
	b := ui.ButtonBase(c).Size(28, 26).Center().Label(label).Disabled(disabled)
	bg, ink := ui.Transparent, pal.ink
	if disabled {
		ink = pal.muted.Alpha(0.45)
	} else if b.Pressed() {
		bg = pal.btnPress
	} else if b.Hovered() {
		bg = pal.btnHover
	}
	b.Background(bg).Children(func() {
		ui.Text(c, symbol).FontSize(14).FontWeight(500).TextColor(ink).SingleLine()
	})
	return b.Clicked()
}
