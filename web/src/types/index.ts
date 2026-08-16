export type TimesheetVisibility = 'public' | 'project' | 'private'
export type TimesheetStatus = 'draft' | 'published' | 'archived'

export interface User { id: string; email: string; display_name: string; role: 'platform_admin' | 'user' }
export interface Timesheet {
  id: string
  project_id: string
  title: string
  body: string
  type: string
  visibility: TimesheetVisibility
  status: TimesheetStatus
  priority: number
  tags: string[]
  creator_id: string
  updated_at: string
}
export interface Page<T> { items: T[]; page: number; page_size: number }
