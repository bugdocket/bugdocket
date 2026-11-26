import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ContextBreakdown } from './ContextBreakdown'
import type { ContextGroup } from '@/lib/api'

const sku: ContextGroup = {
  key: 'sku',
  kind: 'spread',
  total: 10,
  distinct: 9,
  values: Array.from({ length: 9 }, (_, i) => ({ value: `SKU-${i}`, count: i === 0 ? 2 : 1 })),
}

describe('ContextBreakdown', () => {
  it('opens the full list from the remainder', async () => {
    const user = userEvent.setup()
    render(<ContextBreakdown issueId="OPS-9" context={[sku]} />)
    expect(screen.getByText('9 distinct / 10 total')).toBeInTheDocument()
    expect(screen.queryByText('SKU-8')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '1 more' }))
    expect(screen.getByRole('dialog')).toHaveTextContent('SKU-8')
    expect(screen.getByRole('button', { name: 'Download CSV' })).toBeInTheDocument()
  })
})
