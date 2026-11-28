import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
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

  it('expands every object from Expand all', () => {
    render(<JsonTree value={value} />)
    fireEvent.click(screen.getByRole('button', { name: 'Expand all' }))
    expect(screen.getByText('deep:')).toBeInTheDocument()
    expect(screen.getByText('true')).toBeInTheDocument()
  })

  it('closes every object from Collapse all', () => {
    render(<JsonTree value={value} />)
    fireEvent.click(screen.getByRole('button', { name: 'Collapse all' }))
    expect(screen.queryByText('sku:')).not.toBeInTheDocument()
    expect(screen.queryByText('deep:')).not.toBeInTheDocument()
    expect(screen.getByText('event_id:')).toBeInTheDocument()
  })

  it('copies the JSON payload', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    render(<JsonTree value={value} />)
    fireEvent.click(screen.getByRole('button', { name: 'Copy' }))
    expect(writeText).toHaveBeenCalledWith(JSON.stringify(value, null, 2))
    expect(await screen.findByRole('button', { name: 'Copied' })).toBeInTheDocument()
  })
})
