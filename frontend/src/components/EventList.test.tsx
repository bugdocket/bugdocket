import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip'
import type { EventListItem } from '@/lib/api'
import { EventList } from './EventList'

const navigate = vi.hoisted(() => vi.fn())

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
}))

function row(): EventListItem {
  return {
    event_id: 'abc',
    timestamp: '2026-11-25T15:38:29Z',
    issue_public_id: 'APP-1',
    issue_title: 'ValueError: boom',
    issue_status: 'open',
  }
}

function renderList(events: EventListItem[] = [row()]) {
  return render(
    <TooltipProvider>
      <EventList events={events} total={events.length} empty="No events yet." />
    </TooltipProvider>,
  )
}

describe('EventList', () => {
  afterEach(() => {
    cleanup()
    navigate.mockReset()
  })

  it('opens the event when the row is clicked', () => {
    renderList()
    fireEvent.click(screen.getByText('ValueError: boom'))
    expect(navigate).toHaveBeenCalledWith({ to: '/events/$eventId', params: { eventId: 'abc' } })
  })

  it('orders the columns and shows a short event id', () => {
    renderList([{ ...row(), event_id: 'eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee' }])
    expect(screen.getAllByRole('columnheader').map((cell) => cell.textContent)).toEqual([
      'Event',
      'Issue',
      'Level',
      'When',
      'Status',
      'Project',
      'Team',
      'Environment',
      'Release',
    ])
    expect(screen.getByText('eeeeeeee')).toBeInTheDocument()
  })

  it('sorts When, Issue, Status, and Level through the callback', () => {
    const onSortChange = vi.fn()
    render(
      <TooltipProvider>
        <EventList events={[row()]} total={1} empty="No events yet." onSortChange={onSortChange} />
      </TooltipProvider>,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Issue' }))
    fireEvent.click(screen.getByRole('button', { name: 'Status' }))
    fireEvent.click(screen.getByRole('button', { name: 'Level' }))
    fireEvent.click(screen.getByRole('button', { name: 'When' }))
    expect(onSortChange.mock.calls).toEqual([
      ['title', 'asc'],
      ['status', 'asc'],
      ['level', 'asc'],
      ['timestamp', 'asc'],
    ])
  })

  it('shows the empty state', () => {
    renderList([])
    expect(screen.getByText('No events yet.')).toBeInTheDocument()
  })

  it('shows a fetch failure instead of an empty list', () => {
    render(
      <TooltipProvider>
        <EventList empty="No events yet." error={new Error('internal error')} />
      </TooltipProvider>,
    )
    expect(screen.getByText('internal error')).toBeInTheDocument()
  })

  it('keeps previous rows and shows a banner when a refresh fails', () => {
    render(
      <TooltipProvider>
        <EventList events={[row()]} total={1} empty="No events yet." error={new Error('internal error')} />
      </TooltipProvider>,
    )
    expect(screen.getByText('ValueError: boom')).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('internal error')
  })
})
