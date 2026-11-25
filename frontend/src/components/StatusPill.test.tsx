import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { StatusPill } from './StatusPill'

describe('StatusPill', () => {
  it('shows the issue status', () => {
    render(<StatusPill status="open" />)
    expect(screen.getByText('open')).toBeInTheDocument()
  })

  it('renders resolved', () => {
    render(<StatusPill status="resolved" />)
    expect(screen.getByText('resolved')).toBeInTheDocument()
  })
})
