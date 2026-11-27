import { describe, expect, it } from 'vitest'
import { groupingFrom, normaliseMessage } from './grouping'
import type { Issue } from './api'

describe('normaliseMessage', () => {
  it('replaces numbers, UUIDs, and dates', () => {
    expect(
      normaliseMessage('user 123 had 550e8400-e29b-41d4-a716-446655440000 at 2026-01-02T09:12:00Z'),
    ).toBe('user <num> had <uuid> at <date>')
  })

  it('leaves plain text', () => {
    expect(normaliseMessage('plain')).toBe('plain')
  })

  it('replaces a trailing number', () => {
    expect(normaliseMessage('id=99')).toBe('id=<num>')
  })
})

describe('groupingFrom', () => {
  const issue = {
    fingerprint: 'fp',
    exception_type: 'ValueError',
    culprit: 'app.py in foo',
  } as Issue

  it('uses issue fields when there is no event', () => {
    const g = groupingFrom(issue)
    expect(g.fingerprint).toBe('fp')
    expect(g.exception_type).toBe('ValueError')
    expect(g.culprit).toBe('app.py in foo')
    expect(g.message).toBe('')
    expect(g.normalised_message).toBe('')
  })

  it('fills message from the selected event', () => {
    const g = groupingFrom(issue, { message: 'user 2 failed', culprit: '', exceptions: [] } as never)
    expect(g.message).toBe('user 2 failed')
    expect(g.normalised_message).toBe('user <num> failed')
    expect(g.culprit).toBe('app.py in foo')
  })
})
