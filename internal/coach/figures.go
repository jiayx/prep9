//go:build !js && !ios && !android

package coach

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
)

var errFigure = errors.New("无法读取完整的本题图片。可取消附图，写下你看到的关键数据再试")

// Give Codex only the displayed pixels. Neither the original file name nor
// metadata, trailing bytes or a path supplied by a test pack reaches the CLI.
func (f *Figures) prepare(ctx context.Context, dir string) ([]string, error) {
	if f.Count < 1 || f.Count > 8 || f.Read == nil {
		return nil, errFigure
	}
	files := make([]string, 0, f.Count)
	for i := range f.Count {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		raw, err := f.Read(i)
		if err != nil || len(raw) > 20<<20 {
			return nil, errFigure
		}
		size, _, err := image.DecodeConfig(bytes.NewReader(raw))
		if err != nil || size.Width <= 0 || size.Height <= 0 || size.Width > 24_000_000/size.Height {
			return nil, errFigure
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, errFigure
		}
		name := filepath.Join(dir, fmt.Sprintf("figure-%d.png", i+1))
		out, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return nil, errSetup
		}
		err = png.Encode(out, img)
		if closeErr := out.Close(); err != nil || closeErr != nil {
			return nil, errSetup
		}
		files = append(files, name)
	}
	return files, nil
}
