import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { EventList } from './EventList'
import type { IssueDetail } from '@/lib/api'

function detail(events: IssueDetail['events']): IssueDetail {
  return {
    issue: { count: events.length },
    events,
  } as IssueDetail
}

describe('EventList', () => {
  it('shows each event tag as a labeled badge', () => {
    render(
      <EventList
        data={detail([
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
