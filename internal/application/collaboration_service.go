package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry023/internal/domain"
)

type CollaborationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewCollaborationService(repo Repository, clock Clock, ids IDGenerator) *CollaborationService {
	return &CollaborationService{repo: repo, clock: clock, ids: ids}
}

func (s *CollaborationService) Comment(ctx context.Context, actorID, timesheetID, body string, mentions []string, meta RequestMeta) (domain.Comment, error) {
	timesheet, err := s.repo.TimesheetByID(ctx, timesheetID)
	if err != nil {
		return domain.Comment{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Comment{}, err
	}
	member, _ := s.repo.Membership(ctx, timesheet.ProjectID, actorID)
	if !domain.CanViewTimesheet(actor, timesheet, &member) || strings.TrimSpace(body) == "" {
		return domain.Comment{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	comment := domain.Comment{ID: s.ids.New(), TimesheetID: timesheetID, AuthorID: actorID, Body: strings.TrimSpace(body), Mentions: append([]string(nil), mentions...), CreatedAt: now}
	if err := s.repo.CreateComment(ctx, comment); err != nil {
		return domain.Comment{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ProjectID: timesheet.ProjectID, ActorID: actorID, TimesheetID: timesheet.ID, Kind: "comment.created", CreatedAt: now})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: timesheet.ProjectID, Action: "comment.create", TargetType: "comment", TargetID: comment.ID, RequestID: meta.RequestID, CreatedAt: now})
	return comment, nil
}

func (s *CollaborationService) Comments(ctx context.Context, actorID, timesheetID string) ([]domain.Comment, error) {
	timesheet, err := s.repo.TimesheetByID(ctx, timesheetID)
	if err != nil {
		return nil, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, timesheet.ProjectID, actorID)
	if !domain.CanViewTimesheet(actor, timesheet, &member) {
		return nil, domain.ErrForbidden
	}
	return s.repo.ListComments(ctx, timesheetID)
}
