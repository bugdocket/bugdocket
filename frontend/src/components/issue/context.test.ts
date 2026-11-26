import { describe, expect, it } from 'vitest'
import { contextCount, contextCsv, contextSummary } from './context'

describe('contextCount', () => {
  it('shows distinct values against the total', () => {
    expect(contextCount(6, 284)).toBe('6 distinct / 284 total')
  })
})

describe('contextSummary', () => {
  it('pluralises the key for the issue header', () => {
    expect(contextSummary('sku', 205)).toBe('205 skus')
    expect(contextSummary('warehouse_id', 6)).toBe('6 warehouses')
    expect(contextSummary('warehouse_id', 1)).toBe('1 warehouse')
  })
})

describe('contextCsv', () => {
  it('quotes values that contain commas', () => {
    const csv = contextCsv({
      total: 4,
      values: [
        { value: 'A,B', count: 3 },
        { value: 'plain', count: 1 },
      ],
    })
    expect(csv).toBe('value,count,percent\n"A,B",3,75\nplain,1,25')
  })
})
