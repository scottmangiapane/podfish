package directory

import "testing"

func TestCoverTokens(t *testing.T) {
	d := New(nil, "", "key", "secret")
	const image = "https://example.com/cover.jpg"
	if got, ok := d.CoverURL(d.CoverToken(image)); !ok || got != image {
		t.Errorf("got %q, %v", got, ok)
	}
	other := New(nil, "", "key", "other secret")
	for _, token := range []string{"", "abc", "!", other.CoverToken(image)} {
		if _, ok := d.CoverURL(token); ok {
			t.Errorf("%q should be rejected", token)
		}
	}
}
