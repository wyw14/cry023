package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	ProjectID string         `json:"project_id"`
	ActorID     string         `json:"actor_id"`
	TimesheetID      string         `json:"timesheet_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	ProjectID string         `json:"project_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Projects    int            `json:"active_projects"`
	Published     int            `json:"published_timesheets"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleTimesheets  int            `json:"visible_timesheets"`
	PrivateHidden int            `json:"-"`
}
