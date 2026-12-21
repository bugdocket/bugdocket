import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  emptyFingerprintCond,
  FingerprintConditionsEditor,
  fingerprintConditionSummary,
} from './FingerprintConditionsEditor'

describe('fingerprintConditionSummary', () => {
  it('is an em dash when empty', () => {
    expect(fingerprintConditionSummary(undefined)).toBe('—')
    expect(fingerprintConditionSummary([])).toBe('—')
  })

  it('joins field equals value and tag keys', () => {
    expect(fingerprintConditionSummary([{ field: 'exception_type', value: 'Operational*' }])).toBe(
      'exception_type=Operational*',
    )
    expect(fingerprintConditionSummary([{ field: 'tag', key: 'service', value: 'bill*' }])).toBe(
      'tag service=bill*',
    )
  })
})

describe('emptyFingerprintCond', () => {
  it('starts as exception type', () => {
    expect(emptyFingerprintCond()).toEqual({ field: 'exception_type', value: '' })
  })
})

describe('FingerprintConditionsEditor', () => {
  afterEach(cleanup)

  it('adds a condition', () => {
    const onChange = vi.fn()
    render(<FingerprintConditionsEditor conditions={[emptyFingerprintCond()]} onChange={onChange} />)
    fireEvent.click(screen.getByRole('button', { name: 'Add condition' }))
    expect(onChange).toHaveBeenCalledWith([
      { field: 'exception_type', value: '' },
      { field: 'exception_type', value: '' },
    ])
  })
})
