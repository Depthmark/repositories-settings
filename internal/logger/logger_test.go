package logger

import (
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain value is unchanged", "octo/repo", "octo/repo"},
		{"line breaks are escaped", "a\r\nlevel=ERROR", `a\r\nlevel=ERROR`},
		{"long value is cut", strings.Repeat("x", maxValueLen+1), strings.Repeat("x", maxValueLen)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Clean(tt.in); got != tt.want {
				t.Errorf("Clean(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
