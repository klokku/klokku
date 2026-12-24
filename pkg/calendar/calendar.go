package calendar

import (
	"context"
	"time"
)

type Calendar interface {
	AddEvent(ctx context.Context, event Event) ([]Event, error)
	GetEvents(ctx context.Context, from time.Time, to time.Time) ([]Event, error)
	ModifyEvent(ctx context.Context, event Event) ([]Event, error)
	GetLastEvents(ctx context.Context, limit int) ([]Event, error)
	DeleteEvent(ctx context.Context, eventUid string) error
	// ClearPeriod makes room for an event that takes over the given period. Events that started before the period
	// end where it begins, and events that started within it are deleted. Either all changes are saved or none.
	ClearPeriod(ctx context.Context, from time.Time, to time.Time) error
}
