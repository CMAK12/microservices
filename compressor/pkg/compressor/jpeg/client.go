package jpeg

import (
	"image"
	"image/jpeg"
	"io"
)

type JPEGCompressor struct {
	options *jpeg.Options
}

func New() *JPEGCompressor {
	return &JPEGCompressor{
		options: &jpeg.Options{
			Quality: 50,
		},
	}
}

func (jc *JPEGCompressor) Compress(data io.Reader) (io.ReadCloser, error) {
	img, _, err := image.Decode(data) // Ignore format cause we already know it's JPEG
	if err != nil {
		return nil, err
	}

	var out io.ReadWriteCloser
	if err := jpeg.Encode(out, img, jc.options); err != nil {
		return nil, err
	}

	return out, nil
}
