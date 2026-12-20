import { describe, expect, it } from 'vitest'
import { historyLabel } from './HistoryList'
import type { HistoryEntry } from '@/lib/api'

function entry(kind: HistoryEntry['kind'], detail?: HistoryEntry['detail']): HistoryEntry {
  return { id: '1', kind, created_at: '2026-01-01T00:00:00Z', detail }
}

describe('historyLabel', () => {
  it('names the assignee', () => {
    expect(historyLabel(entry('assigned', { assignee_name: 'Nick', assignee_email: 'n@x' }))).toBe('Assigned to Nick')
  })

  it('falls back to email', () => {
    expect(historyLabel(entry('assigned', { assignee_email: 'n@x' }))).toBe('Assigned to n@x')
  })

  it('describes a project move with public ids', () => {
    expect(
      historyLabel(
        entry('moved', {
          from_project_key: 'APP',
          to_project_key: 'PAY',
          from_public_id: 'APP-12',
          to_public_id: 'PAY-7',
        }),
      ),
    ).toBe('Moved from APP to PAY (APP-12 → PAY-7)')
  })

  it('keeps status labels', () => {
    expect(historyLabel(entry('resolved'))).toBe('Resolved')
    expect(historyLabel(entry('unassigned'))).toBe('Unassigned')
    expect(historyLabel(entry('archived'))).toBe('Archived')
    expect(historyLabel(entry('unarchived'))).toBe('Unarchived')
  })

  it('describes mute duration', () => {
    expect(historyLabel(entry('muted', { forever: true }))).toBe('Muted forever')
    expect(historyLabel(entry('muted', { muted_until: '2026-01-02T00:00:00Z' }))).toMatch(/^Muted until /)
    expect(historyLabel(entry('unmuted', { reason: 'expired' }))).toBe('Mute expired')
  })

  it('labels a comment', () => {
    expect(historyLabel(entry('commented'))).toBe('Comment')
  })
})
