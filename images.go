package main

import (
	"bytes"
	"image"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

// A preview never needs network access. Resolve local pictures relative to
// the document, without allowing a link to lead outside its directory.
func localImages(dir string) func(string) (ui.ImageSource, error) {
	return func(src string) (ui.ImageSource, error) {
		u, err := url.Parse(src)
		if err != nil || u.Scheme != "" || u.Host != "" || !filepath.IsLocal(u.Path) {
			return nil, os.ErrNotExist
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		info, err := root.Stat(u.Path)
		const limit = 16 << 20
		if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
			return nil, os.ErrInvalid
		}
		f, err := root.Open(u.Path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, limit+1))
		if err != nil || len(data) > limit {
			return nil, os.ErrInvalid
		}
		if strings.EqualFold(filepath.Ext(u.Path), ".svg") {
			return ui.ParseSVG(data)
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || int64(cfg.Width)*int64(cfg.Height) > 24_000_000 {
			return nil, os.ErrInvalid
		}
		return ui.DecodeBitmapScaled(data, 1600)
	}
}
