package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const name = "Tacode"

type application struct {
	docs     *mygo.Documents[fileVersion]
	windows  map[*mygo.Window]*sheet
	scratch  *mygo.Window
	settings *mygo.Window
	family   string
	fontSize float32
}

type sheet struct {
	doc  *mygo.Document[fileVersion]
	page *page
}

// An input event may have updated the editor before the next frame. Flush
// it before the document controller decides whether to ask about saving.
func (s *sheet) sync() {
	f := s.doc.Content()
	if f.buffer.Version() != f.text.Version() {
		f.capture()
		s.doc.Set(f)
	}
}

func (a *application) configure() {
	mygo.App.SetName(name)
	mygo.App.SetLanguages("zh-Hans")
	mygo.Theme.SetSource(readAppearance())
	a.family = readFamily()
	a.fontSize = readFontSize()
	a.windows = make(map[*mygo.Window]*sheet)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		for _, s := range a.windows {
			s.sync()
		}
	})
	types := []mygo.DocumentType{
		{Name: "纯文本", Extensions: []string{"txt", "text", "log"}},
		{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown", "mkd"}},
		{Name: "其他文本", Extensions: []string{"csv", "tsv", "json", "yaml", "yml", "toml", "ini", "xml", "html", "css", "js", "go", "py", "sh"}},
	}
	var extensions []string
	for _, t := range types {
		extensions = append(extensions, t.Extensions...)
	}
	mygo.App.SetOpenFileExtensions(extensions...)
	a.docs = mygo.NewDocuments(mygo.DocumentsOptions[fileVersion]{
		Types: types,
		New:   func() fileVersion { return newText("") },
		Read:  readText, Write: writeText, Equal: sameText,
		Window: a.window, Autosave: mygo.AutosaveOff, AskOnQuit: true,
	})
	// MyGo's macOS document controller otherwise stays running with no windows.
	mygo.App.OnWindowAllClosed(mygo.App.Quit)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { mygo.App.Dock.Hide() })
	mygo.App.WhenReady(func() { mygo.App.SetMenu(a.menu()) })
}

func (a *application) window(doc *mygo.Document[fileVersion]) *mygo.Window {
	s := &sheet{doc: doc, page: newPage(doc.Content().buffer)}
	s.page.edit.Font = editorFontWithSize(a.family, a.currentFontSize())
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: doc.Name(), Width: 820, Height: 600, MinWidth: 344, MinHeight: 220,
		BackgroundColor:      "light-dark(#fdfcf8, #1c1e20)",
		TitleBarStyle:        mygo.TitleBarHiddenInset,
		TitleBarHeight:       barHeight,
		TrafficLightPosition: &mygo.Point{X: 14, Y: (barHeight - 14) / 2},
		StateKey:             "editor",
		Content: ui.View(func(c *ui.Context) {
			s.sync()
			s.page.draw(c, doc.State())
		}),
	})
	w.OnClose(func(*mygo.CloseEvent) { s.sync() })
	w.OnClosed(func() {
		delete(a.windows, w)
		if len(a.windows) == 0 && a.settings != nil {
			a.settings.Close()
		}
		if a.scratch == w {
			a.scratch = nil
		}
	})
	w.OnFileDrop(func(e *mygo.FileDropEvent) {
		go a.openFiles(e.Paths)
	})
	doc.OnReload(func() {
		s.page.load(doc.Content().buffer)
		w.Invalidate()
	})
	doc.OnStateChange(func(mygo.DocumentState) { w.Invalidate() })

	if len(a.windows) == 0 && doc.Path() == "" && !doc.IsEdited() {
		a.scratch = w
	}
	a.windows[w] = s
	// Open over the untouched launch window. An explicit new window or
	// a scratchpad the user has edited is always kept.
	if blank := a.scratch; blank != nil && blank != w {
		a.scratch = nil
		old := a.windows[blank]
		if doc.Path() != "" && old.doc.Path() == "" && !old.doc.IsEdited() && old.page.edit.Buffer.Version() == 0 {
			blank.Close()
		}
	}
	return w
}

func (a *application) openFiles(paths []string) {
	for _, path := range paths {
		info, err := os.Stat(path)
		if err == nil {
			if !info.Mode().IsRegular() {
				err = errors.New("请选择普通文本文件。")
			} else {
				_, err = a.docs.Open(path)
			}
		}
		showError(nil, "无法打开 "+filepath.Base(path), err)
	}
}

// Let extensionless files and other plain text through the system picker.
// readText validates the actual bytes before creating an editable document.
func (a *application) chooseFiles() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: mygo.FocusedWindow(), Multiple: true})
	if err != nil {
		showError(nil, "无法打开文件", err)
		return
	}
	a.openFiles(paths)
}

func showError(w *mygo.Window, title string, err error) {
	if err != nil && !errors.Is(err, mygo.ErrCanceled) {
		mygo.Dialog.Message(mygo.MessageOptions{
			Parent: w, Type: mygo.MessageError, Message: title, Detail: err.Error(),
		})
	}
}

func (a *application) menu() *mygo.Menu {
	action := func(label, shortcut string, run func(*sheet)) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: shortcut, Click: func(_ *mygo.MenuItem, w *mygo.Window) {
			if w == nil {
				w = mygo.FocusedWindow()
			}
			if s := a.windows[w]; s != nil {
				s.sync()
				run(s)
				w.Invalidate()
			}
		}}
	}
	save := func(as bool) func(*sheet) {
		return func(s *sheet) {
			go func() {
				var err error
				if as {
					err = s.doc.SaveAs("")
				} else {
					err = s.doc.Save()
				}
				showError(s.doc.Window(), "无法保存文件", err)
			}()
		}
	}
	appearance := func(label string, mode mygo.ThemeSource) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Type: mygo.MenuItemRadio, Checked: mygo.Theme.Source() == mode,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				mygo.Theme.SetSource(mode)
				storePreference("appearance", string(mode))
			}}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout}, mygo.Separator(),
			{Label: "设置…", Accelerator: "Cmd+,", Click: func(*mygo.MenuItem, *mygo.Window) { a.showSettings() }},
			mygo.Separator(), {Role: mygo.RoleServices}, mygo.Separator(),
			{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide},
			mygo.Separator(), {Role: mygo.RoleQuit},
		}},
		{Label: "文件", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleNew},
			{Label: "打开…", Accelerator: "Cmd+O", Click: func(*mygo.MenuItem, *mygo.Window) { go a.chooseFiles() }},
			{Role: mygo.RoleOpenRecent},
			mygo.Separator(), {Role: mygo.RoleClose},
			action("保存", "Cmd+S", save(false)), action("另存为…", "Cmd+Shift+S", save(true)),
			{Role: mygo.RoleRevert},
		}},
		{Label: "编辑", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo}, {Role: mygo.RoleRedo}, mygo.Separator(),
			{Role: mygo.RoleCut}, {Role: mygo.RoleCopy}, {Role: mygo.RolePaste}, {Role: mygo.RoleSelectAll},
			mygo.Separator(), action("查找…", "Cmd+F", func(s *sheet) {
				s.page.setPreview(false)
				s.page.focusEditor = false
				s.page.edit.Run(editor.Find)
			}),
		}},
		{Label: "显示", Submenu: []*mygo.MenuItem{
			action("切换 Markdown 预览", "Cmd+Shift+P", func(s *sheet) { s.page.setPreview(!s.page.preview) }),
			mygo.Separator(),
			{Label: "放大字体", Accelerator: "Cmd+=", Click: func(*mygo.MenuItem, *mygo.Window) { a.changeFontSize(a.currentFontSize() + 1) }},
			{Label: "缩小字体", Accelerator: "Cmd+-", Click: func(*mygo.MenuItem, *mygo.Window) { a.changeFontSize(a.currentFontSize() - 1) }},
			{Label: "实际大小", Accelerator: "Cmd+0", Click: func(*mygo.MenuItem, *mygo.Window) { a.changeFontSize(defaultFontSize) }},
			mygo.Separator(), appearance("跟随系统", mygo.ThemeSystem), appearance("浅色", mygo.ThemeLight), appearance("深色", mygo.ThemeDark),
			mygo.Separator(), {Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
	})
}

func main() {
	var a application
	a.configure()
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
