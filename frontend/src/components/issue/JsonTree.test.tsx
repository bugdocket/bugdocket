import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { JsonTree } from './JsonTree'

const value = {
  event_id: 'abc',
  extra: { sku: 'X', nested: { deep: true } },
}

describe('JsonTree', () => {
  afterEach(cleanup)

  it('opens first-level objects and keeps nested ones collapsed', () => {
    render(<JsonTree value={value} />)
    expect(screen.getByText('event_id:')).toBeInTheDocument()
    expect(screen.getByText('"abc"')).toBeInTheDocument()
    expect(screen.getByText('sku:')).toBeInTheDocument()
    expect(screen.getByText('"X"')).toBeInTheDocument()
    expect(screen.queryByText('deep:')).not.toBeInTheDocument()
  })

  it('expands a nested object when opened', () => {
    render(<JsonTree value={value} />)
    fireEvent.click(screen.getByText('nested:'))
    expect(screen.getByText('deep:')).toBeInTheDocument()
    expect(screen.getByText('true')).toBeInTheDocument()
  })
})
