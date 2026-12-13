package common

import "testing"

func TestResolveHost(t *testing.T) {
	ok := map[string]string{
		"":                          DefaultAPIHost,
		"https://api.weixin.qq.com": "https://api.weixin.qq.com",
		"https://proxy.example/wx/": "https://proxy.example/wx",
		"http://127.0.0.1:8080":     "http://127.0.0.1:8080",
		"http://localhost:9000/":    "http://localhost:9000",
		"http://[::1]:8080":         "http://[::1]:8080",
	}
	for in, want := range ok {
		got, err := ResolveHost(in)
		if err != nil || got != want {
			t.Errorf("ResolveHost(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		"http://api.weixin.qq.com", "ftp://x.example", "api.weixin.qq.com",
		"https://u:p@x.example", "https://x.example?a=b", "https://x.example#f", "https://",
	} {
		if got, err := ResolveHost(in); err == nil {
			t.Errorf("ResolveHost(%q) = %q, want error", in, got)
		}
	}
}

func TestMask(t *testing.T) {
	if Mask("") != "" || Mask("s3cret") != Redacted {
		t.Fatalf("Mask: %q %q", Mask(""), Mask("s3cret"))
	}
}
