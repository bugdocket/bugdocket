import { describe, expect, it } from 'vitest'
import { conditionSummary, emptyCond } from './ConditionsEditor'

describe('conditionSummary', () => {
  it('is an em dash when empty', () => {
    expect(conditionSummary(undefined)).toBe('—')
    expect(conditionSummary([])).toBe('—')
  })

  it('joins field equals value', () => {
    expect(conditionSummary([{ field: 'environment', op: 'eq', value: 'staging' }])).toBe('environment=staging')
  })

  it('formats tag conditions', () => {
    expect(conditionSummary([{ field: 'tag', key: 'service', op: 'eq', value: 'billing' }])).toBe(
      'tag service=billing',
    )
  })
})

describe('emptyCond', () => {
  it('starts as production environment', () => {
    expect(emptyCond()).toEqual({ field: 'environment', value: 'production', op: 'eq' })
  })
})
