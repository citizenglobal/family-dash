package config_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"family-dashboard/config"
)

func TestLoadSources(t *testing.T) {
	t.Run("valid JSON file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "sources.json")
		const body = `{"sources":[{"name":"alice","type":"sportadmin","url":"https://example.com/a.ics"},{"name":"bob","type":"sportadmin","url":"https://example.com/b.ics"}],"school":{"name":"Nya Elementar","rssUrl":"https://skolmaten.se/api/4/rss/day/nya-elementar?locale=en"},"location":{"lat":59.33,"lon":18.07}}`
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		cfg, err := config.Load(path)
		if err != nil {
			t.Fatalf("Load(%q) unexpected error: %v", path, err)
		}
		want := []config.Source{
			{Name: "alice", Type: "sportadmin", URL: "https://example.com/a.ics"},
			{Name: "bob", Type: "sportadmin", URL: "https://example.com/b.ics"},
		}
		if len(cfg.Sources) != len(want) {
			t.Fatalf("Load(%q).Sources = %+v, want %+v", path, cfg.Sources, want)
		}
		for i := range want {
			if cfg.Sources[i] != want[i] {
				t.Errorf("cfg.Sources[%d] = %+v, want %+v", i, cfg.Sources[i], want[i])
			}
		}
		wantSchool := config.School{Name: "Nya Elementar", RSSURL: "https://skolmaten.se/api/4/rss/day/nya-elementar?locale=en"}
		if cfg.School != wantSchool {
			t.Errorf("cfg.School = %+v, want %+v", cfg.School, wantSchool)
		}
		wantLocation := config.Location{Lat: 59.33, Lon: 18.07}
		if cfg.Location != wantLocation {
			t.Errorf("cfg.Location = %+v, want %+v", cfg.Location, wantLocation)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "does-not-exist.json")
		if _, err := config.Load(path); err == nil {
			t.Fatalf("Load(%q) = nil error, want error", path)
		}
	})

	t.Run("malformed JSON", func(t *testing.T) {
		f, err := os.CreateTemp(t.TempDir(), "sources-*.json")
		if err != nil {
			t.Fatalf("CreateTemp: %v", err)
		}
		if _, err := f.WriteString(`{not valid json`); err != nil {
			t.Fatalf("WriteString: %v", err)
		}
		if err := f.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		if _, err := config.Load(f.Name()); err == nil {
			t.Fatalf("Load(%q) = nil error, want error", f.Name())
		}
	})
}

func TestAllSchools(t *testing.T) {
	nya := config.School{Name: "Nya Elementar", RSSURL: "https://example.com/nya"}
	steg := config.School{Name: "STEG", RSSURL: "https://example.com/steg"}
	tests := []struct {
		name string
		cfg  config.Config
		want []config.School
	}{
		{name: "none", cfg: config.Config{}, want: nil},
		{name: "single school setting", cfg: config.Config{School: nya}, want: []config.School{nya}},
		{name: "schools list", cfg: config.Config{Schools: []config.School{nya, steg}}, want: []config.School{nya, steg}},
		{name: "school then schools", cfg: config.Config{School: nya, Schools: []config.School{steg}}, want: []config.School{nya, steg}},
		{name: "entries without a feed are skipped", cfg: config.Config{School: config.School{Name: "x"}, Schools: []config.School{{Name: "y"}, steg}}, want: []config.School{steg}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.AllSchools(); !slices.Equal(got, tt.want) {
				t.Errorf("AllSchools() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
