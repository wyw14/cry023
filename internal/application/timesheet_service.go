package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry023/internal/domain"
)

type TimesheetService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateTimesheetInput struct {
	ProjectID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.TimesheetVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewTimesheetService(repo Repository, clock Clock, ids IDGenerator) *TimesheetService {
	return &TimesheetService{repo: repo, clock: clock, ids: ids}
}

func (s *TimesheetService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateTimesheetInput, meta RequestMeta) (domain.Timesheet, error) {
	member, err := s.repo.Membership(ctx, in.ProjectID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Timesheet{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Timesheet{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.ProjectID, actorID, "timesheet.create", idempotencyKey)
	timesheetID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		timesheet := domain.Timesheet{ID: s.ids.New(), ProjectID: in.ProjectID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.TimesheetDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateTimesheet(ctx, timesheet); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ProjectID: in.ProjectID, ActorID: actorID, TimesheetID: timesheet.ID, Kind: "timesheet.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: in.ProjectID, Action: "timesheet.create", TargetType: "timesheet", TargetID: timesheet.ID, RequestID: meta.RequestID, CreatedAt: now})
		return timesheet.ID, nil
	})
	if err != nil {
		return domain.Timesheet{}, err
	}
	return s.repo.TimesheetByID(ctx, timesheetID)
}

func (s *TimesheetService) Transition(ctx context.Context, actorID, timesheetID string, to domain.TimesheetStatus, meta RequestMeta) (domain.Timesheet, error) {
	timesheet, err := s.repo.TimesheetByID(ctx, timesheetID)
	if err != nil {
		return domain.Timesheet{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Timesheet{}, err
	}
	member, _ := s.repo.Membership(ctx, timesheet.ProjectID, actorID)
	if !domain.CanEditTimesheet(actor, timesheet, &member) || !timesheet.CanTransition(to) {
		return domain.Timesheet{}, domain.ErrForbidden
	}
	timesheet.Status = to
	timesheet.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateTimesheet(ctx, timesheet); err != nil {
		return domain.Timesheet{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ProjectID: timesheet.ProjectID, ActorID: actorID, TimesheetID: timesheet.ID, Kind: "timesheet." + string(to), CreatedAt: timesheet.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: timesheet.ProjectID, Action: "timesheet.transition", TargetType: "timesheet", TargetID: timesheet.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: timesheet.UpdatedAt})
	return timesheet, nil
}
