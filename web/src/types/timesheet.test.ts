import { describe, expect, it } from 'vitest'
import type { Timesheet } from './index'

describe('idea timesheet contract', () => {
  it('keeps visibility explicit', () => {
    const timesheet: Timesheet = { id: '1', project_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(timesheet.visibility).toBe('private')
  })
})
