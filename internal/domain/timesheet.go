package domain

import "time"

type TimesheetVisibility string

const (
	VisibilityPublic    TimesheetVisibility = "public"
	VisibilityProject TimesheetVisibility = "project"
	VisibilityPrivate   TimesheetVisibility = "private"
)

type TimesheetStatus string

const (
	TimesheetDraft     TimesheetStatus = "draft"
	TimesheetPublished TimesheetStatus = "published"
	TimesheetArchived  TimesheetStatus = "archived"
)

type Timesheet struct {
	ID          string         `json:"id"`
	ProjectID string         `json:"project_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  TimesheetVisibility `json:"visibility"`
	Status      TimesheetStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	TimesheetID    string    `json:"timesheet_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Timesheet) CanTransition(to TimesheetStatus) bool {
	switch c.Status {
	case TimesheetDraft:
		return to == TimesheetPublished || to == TimesheetArchived
	case TimesheetPublished:
		return to == TimesheetArchived || to == TimesheetDraft
	case TimesheetArchived:
		return to == TimesheetDraft
	default:
		return false
	}
}

func CanViewTimesheet(actor User, timesheet Timesheet, member *Membership) bool {
	if actor.Status != UserActive || timesheet.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if timesheet.CreatorID == actor.ID || timesheet.AssigneeID == actor.ID {
		return true
	}
	switch timesheet.Visibility {
	case VisibilityPublic:
		return timesheet.Status == TimesheetPublished
	case VisibilityProject:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditTimesheet(actor User, timesheet Timesheet, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == timesheet.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
