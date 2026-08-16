import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { Timesheet, Page } from '../types'

export const useTimesheetsStore = defineStore('timesheets', {
  state: () => ({ items: [] as Timesheet[], loading: false, query: '' }),
  actions: {
    async search(projectID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<Timesheet>>(`/projects/${projectID}/timesheets`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(projectID: string, timesheet: Pick<Timesheet, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/projects/${projectID}/timesheets`, timesheet, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})
