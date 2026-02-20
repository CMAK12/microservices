package png

import (
	"bytes"
	"image"
	"image/png"
	"io"
)

type PNGCompressor struct {
	encoder *png.Encoder
}

func New() *PNGCompressor {
	return &PNGCompressor{
		encoder: &png.Encoder{
			CompressionLevel: png.BestCompression,
		},
	}
}

func (pc *PNGCompressor) Compress(data io.Reader) (io.ReadCloser, error) {
	img, _, err := image.Decode(data) // Ignore format cause we already know it's PNG
	if err != nil {
		return nil, err
	}

	buf := new(bytes.Buffer)

	if err := pc.encoder.Encode(buf, img); err != nil {
		return nil, err
	}

	return io.NopCloser(bytes.NewReader(buf.Bytes())), nil
}
