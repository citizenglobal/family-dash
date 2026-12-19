package dashboard

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// LunchMenu is a single day's school lunch menu.
type LunchMenu struct {
	Dishes []string
}

// LunchSource is a port for fetching the school lunch menu; adapters
// implement it.
type LunchSource interface {
	Lunch(ctx context.Context) (LunchMenu, error)
}

// SchoolLunch is one school's lunch feed, labelled with the school's name.
type SchoolLunch struct {
	School string
	Source LunchSource
}

// SchoolLunches combines several schools' lunch feeds into one
// LunchSource. With a single school its dishes are returned as they are.
// With several, each school that has dishes contributes a "<School>:" line
// followed by its dishes, in configured order. A failing school is logged
// and skipped; an error is returned only when every school fails.
type SchoolLunches []SchoolLunch

// Lunch implements LunchSource.
func (s SchoolLunches) Lunch(ctx context.Context) (LunchMenu, error) {
	if len(s) == 1 {
		return s[0].Source.Lunch(ctx)
	}
	var dishes []string
	var errs []error
	for _, school := range s {
		menu, err := school.Source.Lunch(ctx)
		if err != nil {
			slog.Error("fetching lunch menu", "school", school.School, "error", err)
			errs = append(errs, fmt.Errorf("%s: %w", school.School, err))
			continue
		}
		if len(menu.Dishes) == 0 {
			continue
		}
		dishes = append(dishes, school.School+":")
		dishes = append(dishes, menu.Dishes...)
	}
	if len(errs) > 0 && len(errs) == len(s) {
		return LunchMenu{}, errors.Join(errs...)
	}
	return LunchMenu{Dishes: dishes}, nil
}
