import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { GroupingInfo } from '@/lib/api'
import { GroupingPanel } from './GroupingPanel'

const grouping: GroupingInfo = {
  fingerprint: 'abc',
  exception_type: 'LookupError',
  culprit: 'app.py in charge',
  message: 'booking deadbeef',
  normalised_message: 'booking <hex>',
  rewrite_message: 'booking',
  algorithm: 'SDK fingerprint, then the first matching fingerprint rule, then exception type + culprit + rewritten message',
  source: 'default',
  matched_rule: '',
  sdk_fingerprint: [],
}

describe('GroupingPanel', () => {
  it('renders API grouping fields without recomputing normalisation', () => {
    render(<GroupingPanel grouping={grouping} />)
    expect(screen.getByText('Default')).toBeInTheDocument()
    expect(screen.getByText('booking deadbeef')).toBeInTheDocument()
    expect(screen.getByText('booking <hex>')).toBeInTheDocument()
    expect(screen.getByText('booking')).toBeInTheDocument()
  })

  it('names the matched fingerprint rule', () => {
    render(<GroupingPanel grouping={{ ...grouping, source: 'rule', matched_rule: 'db down' }} />)
    expect(screen.getByText('Fingerprint rule')).toBeInTheDocument()
    expect(screen.getByText('db down')).toBeInTheDocument()
  })
})
