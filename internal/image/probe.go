package image

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"time"

	_ "golang.org/x/image/webp"
)

type ImageMeta struct {
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	Aspect     string    `json:"aspect"`
	Megapixels float64   `json:"megapixels"`
	FileSizeKB float64   `json:"file_size_kb"`
	SizeBytes  int64     `json:"size_bytes,omitempty"`
	ModTime    time.Time `json:"mod_time,omitempty"`
}

func Probe(path string) (*ImageMeta, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	config, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, err
	}

	meta := &ImageMeta{
		Width:      config.Width,
		Height:     config.Height,
		FileSizeKB: float64(info.Size()) / 1024,
		SizeBytes:  info.Size(),
		ModTime:    info.ModTime(),
		Megapixels: float64(config.Width*config.Height) / 1000000,
	}

	if config.Height > 0 {
		common := gcd(config.Width, config.Height)
		meta.Aspect = fmt.Sprintf("%d:%d", config.Width/common, config.Height/common)
	}

	return meta, nil
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
