package dashboard_test

import (
	"maps"
	"testing"

	dashboard "family-dashboard"
)

func TestInitials(t *testing.T) {
	tests := []struct {
		name   string
		owners []string
		want   map[string]string
	}{
		{name: "distinct first letters", owners: []string{"Kaj", "Lillian"}, want: map[string]string{"Kaj": "K", "Lillian": "L"}},
		{name: "shared first letter gets two", owners: []string{"Eli", "Amadeus", "Aron"}, want: map[string]string{"Eli": "E", "Amadeus": "Am", "Aron": "Ar"}},
		{name: "longer shared prefix", owners: []string{"Elin", "Elias"}, want: map[string]string{"Elin": "Elin", "Elias": "Elia"}},
		{name: "case-insensitive clash", owners: []string{"anna", "Alva"}, want: map[string]string{"anna": "An", "Alva": "Al"}},
		{name: "lowercase single owner uppercased", owners: []string{"åsa"}, want: map[string]string{"åsa": "Å"}},
		{name: "empty owner skipped", owners: []string{"", "Eli"}, want: map[string]string{"Eli": "E"}},
		{name: "no owners", owners: nil, want: map[string]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dashboard.Initials(tt.owners); !maps.Equal(got, tt.want) {
				t.Errorf("Initials(%q) = %v, want %v", tt.owners, got, tt.want)
			}
		})
	}
}
