import { afterEach, describe, expect, it, vi } from 'vitest'
import { formatCompactWhen, formatDay, formatWhen } from './time'

describe('formatWhen', () => {
  it('returns the original string when the date is invalid', () => {
    expect(formatWhen('not-a-date')).toBe('not-a-date')
  })
})

describe('formatCompactWhen', () => {
  afterEach(() => {
    vi.useRealTimers()
  })

  it('says just now under a minute', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-06-01T12:00:00Z'))
    expect(formatCompactWhen('2026-06-01T11:59:20Z')).toBe('just now')
  })

  it('uses minutes and hours', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-06-01T12:00:00Z'))
    expect(formatCompactWhen('2026-06-01T11:10:00Z')).toBe('50 min')
    expect(formatCompactWhen('2026-06-01T09:00:00Z')).toBe('3 hr')
  })

  it('uses days until five days, then the calendar date', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-06-01T12:00:00Z'))
    expect(formatCompactWhen('2026-05-31T12:00:00Z')).toBe('1d')
    expect(formatCompactWhen('2026-05-29T12:00:00Z')).toBe('3d')
    expect(formatCompactWhen('2026-05-27T12:00:01Z')).toBe('4d')
    expect(formatCompactWhen('2026-05-26T12:00:00Z')).toBe(
      new Date('2026-05-26T12:00:00Z').toLocaleDateString(undefined, { month: 'short', day: 'numeric' }),
    )
  })
})

describe('formatDay', () => {
  it('returns the original string when the date is invalid', () => {
    expect(formatDay('nope')).toBe('nope')
  })
})
