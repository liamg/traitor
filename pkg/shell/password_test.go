package shell

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFindShell(t *testing.T) {
	got := findShell()
	if !filepath.IsAbs(got) {
		t.Errorf("findShell() = %q, want an absolute path", got)
	}
	if !strings.HasSuffix(got, "sh") {
		t.Errorf("findShell() = %q, want a shell binary", got)
	}
}

func TestWithStandardPath(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{"empty PATH", []string{"PATH="}, "PATH=" + standardPath},
		{"existing PATH is kept and extended", []string{"PATH=/opt/bin"}, "PATH=/opt/bin:" + standardPath},
		{"no PATH entry", []string{"HOME=/root"}, "PATH=" + standardPath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := withStandardPath(tt.env)
			var path string
			for _, e := range got {
				if strings.HasPrefix(e, "PATH=") {
					path = e
				}
			}
			if path != tt.want {
				t.Errorf("withStandardPath(%v) PATH = %q, want %q", tt.env, path, tt.want)
			}
		})
	}
}
