package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry023/internal/domain"
)

func (s *Store) CreateTimesheet(ctx context.Context, timesheet domain.Timesheet) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.timesheets[timesheet.ID]; exists {
		return domain.ErrConflict
	}
	s.timesheets[timesheet.ID] = cloneTimesheet(timesheet)
	return nil
}

func (s *Store) UpdateTimesheet(ctx context.Context, timesheet domain.Timesheet) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.timesheets[timesheet.ID]; !exists {
		return domain.ErrNotFound
	}
	s.timesheets[timesheet.ID] = cloneTimesheet(timesheet)
	return nil
}

func (s *Store) TimesheetByID(ctx context.Context, id string) (domain.Timesheet, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Timesheet{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	timesheet, ok := s.timesheets[id]
	if !ok {
		return domain.Timesheet{}, domain.ErrNotFound
	}
	return cloneTimesheet(timesheet), nil
}

func (s *Store) ListTimesheets(ctx context.Context, projectID string) ([]domain.Timesheet, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Timesheet, 0, len(s.timesheets))
	for _, timesheet := range s.timesheets {
		if timesheet.ProjectID == projectID && timesheet.DeletedAt == nil {
			items = append(items, cloneTimesheet(timesheet))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.timesheets[comment.TimesheetID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.TimesheetID] = append(s.comments[comment.TimesheetID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, timesheetID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[timesheetID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.ProjectID] = append(s.activities[activity.ProjectID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, projectID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[projectID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
