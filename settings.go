package main

import (
	"log"
	"os"
	"path/filepath"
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

func (a *application) changeFont(family string) {
	a.family = family
	font := editorFont(family)
	for w, s := range a.windows {
		s.page.edit.Font = font
		w.Invalidate()
	}
	storePreference("font", family)
}

func (a *application) showSettings() {
	if a.settings != nil {
		a.settings.Focus()
		return
	}
	choices := fontChoices()
	a.settings = mygo.NewWindow(mygo.WindowOptions{
		Title: "设置", Width: 402, Height: 230, UseContentSize: true,
		DisableResize: true, DisableMaximize: true, DisableMinimize: true, DisableFullScreen: true,
		Content: ui.View(func(c *ui.Context) { a.drawSettings(c, choices) }),
	})
	a.settings.OnClosed(func() { a.settings = nil })
}

func (a *application) drawSettings(c *ui.Context, choices []string) {
	pal := colors(c.Theme().Dark)
	ui.Column(c).Fill().Padding(20, 24).Gap(14).Background(pal.bottom.Mix(pal.top, .7)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(14).Children(func() {
			ui.Text(c, "编辑字体").FontSize(13).TextColor(pal.ink)
			family := a.family
			if ui.Combobox(c.Key("font"), &family, choices).Label("编辑字体").Grow(1).MinWidth(0).Changed() {
				a.changeFont(family)
			}
		})
		font := editorFont(a.family)
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Justify(ui.Center).Padding(0, 16).
			Background(pal.paper).Border(1, pal.outline).Radius(7).Clip().Children(func() {
			for _, sample := range []string{"中文对齐  |  你好，Tacode", "ABCDEFGH  |  0O 1Il  { } [ ]"} {
				ui.Text(c, sample).Font(font.Family).FontSize(font.Size).FontFeatures(font.Features).
					LineHeight(1.6).SingleLine().TextColor(pal.ink)
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			hint := "中英文宽度未按 2∶1 对齐"
			if doubleWidth(font) {
				hint = "1 个汉字与 2 个英文字母等宽"
			}
			ui.Text(c, hint).FontSize(12).TextColor(pal.symbol).Grow(1)
			if ui.Button(c.Key("reset"), "恢复默认").Disabled(a.family == defaultFamily).Clicked() {
				a.changeFont(defaultFamily)
			}
		})
	})
}
