package config

import "testing"

func TestPrivateFeeds(t *testing.T) {
	t.Setenv("PRIVATE_FEEDS", "192.168.1.50, 10.0.0.7/8,fd00::/8")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, prefix := range cfg.PrivateFeeds {
		got = append(got, prefix.String())
	}
	if len(got) != 3 || got[0] != "192.168.1.50/32" || got[1] != "10.0.0.0/8" || got[2] != "fd00::/8" {
		t.Errorf("got %v", got)
	}
	for _, invalid := range []string{"nas.local", "192.168.1.0/33", "192.168.1.50,,"} {
		t.Setenv("PRIVATE_FEEDS", invalid)
		if _, err := Load(); err == nil {
			t.Errorf("%q should be rejected", invalid)
		}
	}
}

func TestPodcastIndexNeedsBothSettings(t *testing.T) {
	t.Setenv("PODCAST_INDEX_KEY", "key")
	if _, err := Load(); err == nil {
		t.Error("a key without a secret should be rejected")
	}
	t.Setenv("PODCAST_INDEX_SECRET", "secret")
	if _, err := Load(); err != nil {
		t.Error(err)
	}
}
