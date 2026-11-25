import { describe, expect, it } from 'vitest'
import { mutedUntilISO } from './mute'

const now = Date.parse('2026-11-25T12:00:00.000Z')

describe('mutedUntilISO', () => {
  it('returns null for forever', () => {
    expect(mutedUntilISO('forever', 2, 'days', now)).toBeNull()
  })

  it('adds preset durations', () => {
    expect(mutedUntilISO('1h', 1, 'hours', now)).toBe('2026-11-25T13:00:00.000Z')
    expect(mutedUntilISO('4h', 1, 'hours', now)).toBe('2026-11-25T16:00:00.000Z')
    expect(mutedUntilISO('1d', 1, 'hours', now)).toBe('2026-11-26T12:00:00.000Z')
    expect(mutedUntilISO('1w', 1, 'hours', now)).toBe('2026-12-02T12:00:00.000Z')
  })

  it('uses the custom amount and unit', () => {
    expect(mutedUntilISO('custom', 3, 'hours', now)).toBe('2026-11-25T15:00:00.000Z')
    expect(mutedUntilISO('custom', 2, 'days', now)).toBe('2026-11-27T12:00:00.000Z')
    expect(mutedUntilISO('custom', 1, 'weeks', now)).toBe('2026-12-02T12:00:00.000Z')
  })

  it('rejects a non-positive custom amount', () => {
    expect(mutedUntilISO('custom', 0, 'days', now)).toBeNull()
    expect(mutedUntilISO('custom', -2, 'hours', now)).toBeNull()
  })
})
