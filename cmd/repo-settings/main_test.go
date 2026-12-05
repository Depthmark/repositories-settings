package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/catalog"
)

func TestParseTrustedJWKSHosts(t *testing.T) {
	got, err := parseTrustedJWKSHosts("https://issuer.example=keys.example,backup.example\nhttps://other.example=other-keys.example")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"https://issuer.example": {"keys.example", "backup.example"},
		"https://other.example":  {"other-keys.example"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, value := range []string{"missing-equals", "=host", "issuer=", "issuer=host,", "issuer=host,other=host"} {
		if _, err := parseTrustedJWKSHosts(value); err == nil {
			t.Errorf("invalid exception %q accepted", value)
		}
	}
}

func TestLoadLanguage(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    catalog.Language
		wantErr bool
	}{
		{name: "unset is English", value: "", want: catalog.English},
		{name: "English", value: "en", want: catalog.English},
		{name: "French", value: "fr", want: catalog.French},
		{name: "unsupported language", value: "de", wantErr: true},
		{name: "region", value: "fr-CA", wantErr: true},
		{name: "upper case", value: "FR", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loadLanguage(func(key string) string {
				if key == "DEFAULT_LANGUAGE" {
					return tt.value
				}
				return ""
			})
			if tt.wantErr {
				if !errors.Is(err, catalog.ErrUnsupportedLanguage) {
					t.Fatalf("loadLanguage(%q) error = %v, want ErrUnsupportedLanguage", tt.value, err)
				}
				// configuration/4: the setting, the allowed values and the value received.
				for _, part := range []string{"DEFAULT_LANGUAGE", `"en"`, `"fr"`, `(got "` + tt.value + `")`} {
					if !strings.Contains(err.Error(), part) {
						t.Errorf("error %q does not contain %s", err, part)
					}
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("loadLanguage(%q) = %q, %v, want %q", tt.value, got, err, tt.want)
			}
		})
	}
}
