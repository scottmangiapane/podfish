package directory

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

// CoverToken stands for the URL of a cover. It's signed, so the server only
// fetches covers that it has shown someone, instead of any address they like.
func (d *Directory) CoverToken(imageURL string) string {
	if imageURL == "" {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(append(d.sign(imageURL), imageURL...))
}

func (d *Directory) CoverURL(token string) (string, bool) {
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(data) <= sha256.Size {
		return "", false
	}
	imageURL := string(data[sha256.Size:])
	return imageURL, hmac.Equal(data[:sha256.Size], d.sign(imageURL))
}

func (d *Directory) sign(imageURL string) []byte {
	mac := hmac.New(sha256.New, []byte("cover:"+d.secret))
	mac.Write([]byte(imageURL))
	return mac.Sum(nil)
}
