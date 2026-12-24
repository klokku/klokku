package calendar_provider

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/klokku/klokku/pkg/calendar"
	"github.com/klokku/klokku/pkg/user"
)

type CalendarProvider struct {
	userService    user.Service
	klokkuCalendar calendar.Calendar
}

func NewCalendarProvider(userService user.Service, klokkuCalendar calendar.Calendar) *CalendarProvider {
	return &CalendarProvider{
		userService:    userService,
		klokkuCalendar: klokkuCalendar,
	}
}

func (c *CalendarProvider) getCalendar(ctx context.Context) (calendar.Calendar, error) {
	currentUser, err := c.userService.GetCurrentUser(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get current user when getting calendar: %w", err)
	}
	switch u := currentUser; u.Settings.EventCalendarType {
	case user.GoogleCalendar:
		return nil, errors.New("google calendar implementation disabled")
	case user.KlokkuCalendar:
		return c.klokkuCalendar, nil
	}
	return nil, errors.New("unknown calendar type")
}

func (c *CalendarProvider) AddEvent(ctx context.Context, event calendar.Event) ([]calendar.Event, error) {
	cal, err := c.getCalendar(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar when adding event: %w", err)
	}
	return cal.AddEvent(ctx, event)
}

func (c *CalendarProvider) GetEvents(ctx context.Context, from time.Time, to time.Time) ([]calendar.Event, error) {
	cal, err := c.getCalendar(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar when getting events: %w", err)
	}
	return cal.GetEvents(ctx, from, to)
}

func (c *CalendarProvider) ModifyEvent(ctx context.Context, event calendar.Event) ([]calendar.Event, error) {
	cal, err := c.getCalendar(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar when modifying event: %w", err)
	}
	return cal.ModifyEvent(ctx, event)
}

func (c *CalendarProvider) GetLastEvents(ctx context.Context, limit int) ([]calendar.Event, error) {
	cal, err := c.getCalendar(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar when getting last events: %w", err)
	}
	return cal.GetLastEvents(ctx, limit)
}

func (c *CalendarProvider) DeleteEvent(ctx context.Context, eventUid string) error {
	cal, err := c.getCalendar(ctx)
	if err != nil {
		return fmt.Errorf("failed to get calendar when deleting event: %w", err)
	}
	return cal.DeleteEvent(ctx, eventUid)
}

func (c *CalendarProvider) ClearPeriod(ctx context.Context, from time.Time, to time.Time) error {
	cal, err := c.getCalendar(ctx)
	if err != nil {
		return fmt.Errorf("failed to get calendar when clearing period: %w", err)
	}
	return cal.ClearPeriod(ctx, from, to)
}
