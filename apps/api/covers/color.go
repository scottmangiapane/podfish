package covers

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
)

const (
	colorSamples = 60 // along the longest side
	hueCount     = 12
	// The least of a cover that has to be colorful, from 0 to 1.
	minColorfulness = 0.03
)

// Color returns a cover's main color, like "#1a2b3c". It's empty for covers
// that are close to black and white.
func (s *Store) Color(ctx context.Context, url string) (string, error) {
	path, err := s.Get(ctx, url, Small)
	if err != nil {
		return "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return "", errors.Join(ErrUnavailable, err)
	}
	return mainColor(img), nil
}

// mainColor averages the pixels of the most common hue. An average of the whole
// cover would be a muddy brown for most of them.
func mainColor(img image.Image) string {
	size := img.Bounds().Size()
	small := average(img, max(1, max(size.X, size.Y)/colorSamples))
	var hues [hueCount]struct{ red, green, blue, weight int }
	for i := 0; i < len(small.Pix); i += 4 {
		red, green, blue := int(small.Pix[i]), int(small.Pix[i+1]), int(small.Pix[i+2])
		weight := max(red, green, blue) - min(red, green, blue) // Grays don't count.
		if weight == 0 {
			continue
		}
		hue := &hues[hueOf(red, green, blue, weight)]
		hue.red += red * weight
		hue.green += green * weight
		hue.blue += blue * weight
		hue.weight += weight
	}

	best := hues[0]
	for _, hue := range hues {
		if hue.weight > best.weight {
			best = hue
		}
	}
	if float64(best.weight) < minColorfulness*255*float64(len(small.Pix)/4) {
		return ""
	}
	return fmt.Sprintf("#%02x%02x%02x", best.red/best.weight, best.green/best.weight, best.blue/best.weight)
}

// hueOf returns which part of the color wheel a color is in, starting with reds.
func hueOf(red, green, blue, spread int) int {
	var sixths float64
	switch max(red, green, blue) {
	case red:
		sixths = float64(green-blue) / float64(spread)
	case green:
		sixths = float64(blue-red)/float64(spread) + 2
	default:
		sixths = float64(red-green)/float64(spread) + 4
	}
	// Half a step is added so that reds, greens, and so on are in the middle of a part.
	return int(sixths*hueCount/6+0.5+hueCount) % hueCount
}
