import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { EventList } from './EventList'
import type { IssueEventSummary } from '@/lib/api'

function events(rows: IssueEventSummary[]): IssueEventSummary[] {
  return rows
}

function manyEvents(n: number): IssueEventSummary[] {
  return Array.from({ length: n }, (_, i) => ({
    event_id: `event-${i + 1}`,
    timestamp: '2026-11-25T15:38:29Z',
    tags: {},
  }))
}

describe('EventList', () => {
  afterEach(cleanup)

  it('shows each event tag as a labeled badge', () => {
    render(
      <EventList
        issueCount={1}
        events={events([
          {
            event_id: 'abc',
            timestamp: '2026-11-25T15:38:29Z',
            platform: 'go',
            tags: { environment: 'production', err_type: 'operational', service: 'order-handler' },
          },
        ])}
        onSelect={() => {}}
      />,
    )
    expect(screen.getByText('environment:')).toBeInTheDocument()
    expect(screen.getByText('production')).toBeInTheDocument()
    expect(screen.getByText('err_type:')).toBeInTheDocument()
    expect(screen.getByText('operational')).toBeInTheDocument()
    expect(screen.getByText('service:')).toBeInTheDocument()
    expect(screen.getByText('order-handler')).toBeInTheDocument()
    expect(screen.getByText('platform:')).toBeInTheDocument()
    expect(screen.getByText('go')).toBeInTheDocument()
  })
})

describe('EventList pagination', () => {
  afterEach(cleanup)

  it('shows a page of 25 events and hides the rest', () => {
    render(<EventList issueCount={30} events={manyEvents(30)} onSelect={() => {}} />)
    expect(screen.getByText('event-1')).toBeInTheDocument()
    expect(screen.getByText('event-25')).toBeInTheDocument()
    expect(screen.queryByText('event-26')).not.toBeInTheDocument()
    expect(screen.getByText('1–25 of 30')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Next' })).toBeEnabled()
  })

  it('shows the next page', () => {
    render(<EventList issueCount={30} events={manyEvents(30)} onSelect={() => {}} />)
    fireEvent.click(screen.getByRole('button', { name: 'Next' }))
    expect(screen.queryByText('event-1')).not.toBeInTheDocument()
    expect(screen.getByText('event-26')).toBeInTheDocument()
    expect(screen.getByText('event-30')).toBeInTheDocument()
    expect(screen.getByText('26–30 of 30')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Previous' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
  })

  it('hides page buttons when everything fits on one page', () => {
    render(<EventList issueCount={3} events={manyEvents(3)} onSelect={() => {}} />)
    expect(screen.getByText('1–3 of 3')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Next' })).not.toBeInTheDocument()
  })
})
