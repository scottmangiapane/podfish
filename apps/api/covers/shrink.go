package covers

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

func shrink(file io.ReadSeeker, size Size) (_ []byte, err error) {
	// A bug in a decoder shouldn't let a broken image take the server down.
	defer func() {
		if recover() != nil {
			err = errors.New("image is broken")
		}
	}()

	// A tiny file can claim to be enormous, so check before decoding it.
	config, _, err := readConfig(file)
	if err != nil {
		return nil, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	src, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	longest := max(config.Width, config.Height)
	// Most of the work is done by averaging, which needs far less memory than the
	// scaler. Only the scaler can do the rest, and it gives sharper results.
	dst := average(src, max(1, longest/int(size)))
	bounds := dst.Bounds()
	if longest = max(bounds.Dx(), bounds.Dy()); longest > int(size) {
		width := max(1, bounds.Dx()*int(size)/longest)
		height := max(1, bounds.Dy()*int(size)/longest)
		scaled := image.NewRGBA(image.Rect(0, 0, width, height))
		draw.CatmullRom.Scale(scaled, scaled.Bounds(), dst, bounds, draw.Src, nil)
		dst = scaled
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// average turns each square of pixels into one. It also replaces transparency
// with white, since JPEG doesn't have any.
func average(src image.Image, factor int) *image.RGBA {
	bounds := src.Bounds()
	width, height := max(1, bounds.Dx()/factor), max(1, bounds.Dy()/factor)
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	strip := image.NewRGBA(image.Rect(0, 0, width*factor, factor))
	for y := range height {
		draw.Draw(strip, strip.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(strip, strip.Bounds(), src, bounds.Min.Add(image.Pt(0, y*factor)), draw.Over)
		for x := range width {
			var sum [4]int
			for row := range factor {
				start := strip.PixOffset(x*factor, row)
				for i, value := range strip.Pix[start : start+4*factor] {
					sum[i%4] += int(value)
				}
			}
			pixel := dst.Pix[dst.PixOffset(x, y):]
			for i := range sum {
				pixel[i] = uint8((sum[i] + factor*factor/2) / (factor * factor))
			}
		}
	}
	return dst
}

// readConfig returns the size and type of an image without opening all of it.
func readConfig(file io.ReadSeeker) (config image.Config, format string, err error) {
	defer func() { // Like in shrink.
		if recover() != nil {
			err = errors.New("image is broken")
		}
	}()
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return image.Config{}, "", err
	}
	if size > maxFileSize {
		return image.Config{}, "", errors.New("image file is too large")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return image.Config{}, "", err
	}
	config, format, err = image.DecodeConfig(file)
	if err != nil {
		return image.Config{}, "", err
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxPixels/config.Height {
		return image.Config{}, "", errors.New("image dimensions are too large")
	}
	return config, format, nil
}
