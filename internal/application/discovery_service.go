package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry023/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, projectID string, filter SearchFilter) ([]domain.Timesheet, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, projectID, actorID)
	timesheets, err := s.repo.ListTimesheets(ctx, projectID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Timesheet, 0, len(timesheets))
	for _, timesheet := range timesheets {
		if !domain.CanViewTimesheet(actor, timesheet, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(timesheet.Title+" "+timesheet.Body), query) {
			continue
		}
		if filter.AuthorID != "" && timesheet.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && timesheet.Status != filter.Status {
			continue
		}
		if filter.From != nil && timesheet.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && timesheet.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(timesheet.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, timesheet)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Timesheet{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, projectID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, projectID, actorID)
	items, err := s.repo.ListActivities(ctx, projectID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.TimesheetID == "" {
			visible = append(visible, item)
			continue
		}
		timesheet, err := s.repo.TimesheetByID(ctx, item.TimesheetID)
		if err == nil && domain.CanViewTimesheet(actor, timesheet, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) ProjectStats(ctx context.Context, actorID, projectID string, now time.Time) (domain.Stats, error) {
	timesheets, err := s.Search(ctx, actorID, projectID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleTimesheets: len(timesheets)}
	for _, timesheet := range timesheets {
		if timesheet.Status == domain.TimesheetPublished {
			stats.Published++
		}
		if timesheet.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[timesheet.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, timesheet.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
