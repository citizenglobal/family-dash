package dashboard_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	dashboard "family-dashboard"
)

// fakeLunch is a canned LunchSource for testing SchoolLunches.
type fakeLunch struct {
	dishes []string
	err    error
}

func (f fakeLunch) Lunch(ctx context.Context) (dashboard.LunchMenu, error) {
	return dashboard.LunchMenu{Dishes: f.dishes}, f.err
}

func TestSchoolLunches(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		schools dashboard.SchoolLunches
		want    []string
		wantErr bool
	}{
		{
			name:    "single school is unlabelled",
			schools: dashboard.SchoolLunches{{School: "Nya Elementar", Source: fakeLunch{dishes: []string{"Fisk"}}}},
			want:    []string{"Fisk"},
		},
		{
			name:    "single failing school returns its error",
			schools: dashboard.SchoolLunches{{School: "Nya Elementar", Source: fakeLunch{err: boom}}},
			wantErr: true,
		},
		{
			name: "two schools are labelled in order",
			schools: dashboard.SchoolLunches{
				{School: "Nya Elementar", Source: fakeLunch{dishes: []string{"Fisk", "Soppa"}}},
				{School: "STEG", Source: fakeLunch{dishes: []string{"Pasta"}}},
			},
			want: []string{"Nya Elementar:", "Fisk", "Soppa", "STEG:", "Pasta"},
		},
		{
			name: "one failing school is skipped",
			schools: dashboard.SchoolLunches{
				{School: "Nya Elementar", Source: fakeLunch{err: boom}},
				{School: "STEG", Source: fakeLunch{dishes: []string{"Pasta"}}},
			},
			want: []string{"STEG:", "Pasta"},
		},
		{
			name: "school without dishes is left out",
			schools: dashboard.SchoolLunches{
				{School: "Nya Elementar", Source: fakeLunch{}},
				{School: "STEG", Source: fakeLunch{dishes: []string{"Pasta"}}},
			},
			want: []string{"STEG:", "Pasta"},
		},
		{
			name: "every school failing is an error",
			schools: dashboard.SchoolLunches{
				{School: "Nya Elementar", Source: fakeLunch{err: boom}},
				{School: "STEG", Source: fakeLunch{err: boom}},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.schools.Lunch(context.Background())
			if (err != nil) != tt.wantErr {
				t.Fatalf("Lunch() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(got.Dishes, tt.want) {
				t.Errorf("Lunch() dishes = %q, want %q", got.Dishes, tt.want)
			}
		})
	}
}
