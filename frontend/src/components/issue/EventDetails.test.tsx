import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip'
import { EventDetails } from './EventDetails'
import type { IssueEventDetail } from '@/lib/api'

function rawEventTrigger() {
  return screen.getByRole('button', { name: 'Raw event' })
}

const event: IssueEventDetail = {
  event_id: 'abc',
  timestamp: '2026-11-25T15:38:29Z',
  tags: {},
  exceptions: [],
  message: 'boom',
  contexts: {
    os: { name: 'Linux', version: '6.8' },
    runtime: { name: 'CPython', version: '3.12' },
  },
  extra: { sku: 'X' },
  payload: {
    event_id: 'abc',
    extra: { sku: 'X', nested: { deep: true } },
  },
}

describe('EventDetails', () => {
  afterEach(cleanup)

  it('shows contexts as key-value rows', () => {
    render(
      <EventDetails event={event} events={[]} trend={[]} onSelectEvent={() => {}} onSelectDate={() => {}} />,
    )
    expect(screen.getByRole('heading', { name: 'Contexts' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'os' })).toBeInTheDocument()
    expect(screen.getByText('Linux')).toBeInTheDocument()
    expect(screen.getByText('CPython')).toBeInTheDocument()
    expect(screen.queryByText(/"os":/)).not.toBeInTheDocument()
  })

  it('shows the raw event as a collapsible tree with the first level open', async () => {
    const user = userEvent.setup()
    render(
      <EventDetails event={event} events={[]} trend={[]} onSelectEvent={() => {}} onSelectDate={() => {}} />,
    )
    expect(rawEventTrigger()).toHaveAttribute('aria-expanded', 'false')
    await user.click(rawEventTrigger())
    expect(rawEventTrigger()).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByText('sku:')).toBeInTheDocument()
    expect(screen.queryByText('deep:')).not.toBeInTheDocument()
  })

  it('keeps the raw event section open when expanding a node or collapsing all', async () => {
    const user = userEvent.setup()
    render(
      <EventDetails event={event} events={[]} trend={[]} onSelectEvent={() => {}} onSelectDate={() => {}} />,
    )
    await user.click(rawEventTrigger())
    expect(rawEventTrigger()).toHaveAttribute('aria-expanded', 'true')
    await user.click(screen.getByText('nested:'))
    expect(rawEventTrigger()).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByText('deep:')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Collapse all' }))
    expect(rawEventTrigger()).toHaveAttribute('aria-expanded', 'true')
  })

  it('puts the stack trace between contexts and the raw event', () => {
    render(
      <EventDetails
        event={{
          ...event,
          exceptions: [
            {
              type: 'System.NullReferenceException',
              value: 'Object reference not set to an instance of an object.',
              frames: [{ filename: 'Index.cshtml.cs', function: 'OnGet', lineno: 22, in_app: true }],
            },
          ],
        }}
        events={[]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    const contexts = screen.getByRole('heading', { name: 'Contexts' })
    const stack = screen.getByText('Stack trace')
    const raw = screen.getByText('Raw event')
    expect(contexts.compareDocumentPosition(stack) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(stack.compareDocumentPosition(raw) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('keeps breadcrumbs collapsed by default', () => {
    render(
      <EventDetails
        event={{
          ...event,
          breadcrumbs: [{ category: 'http', message: 'GET /api' }],
        }}
        events={[]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    expect(screen.getByRole('button', { name: 'Breadcrumbs' })).toHaveAttribute('aria-expanded', 'false')
  })

  it('packs Extra into the same grid as Event, before Tags', () => {
    render(
      <EventDetails
        event={{ ...event, tags: { level: 'error' } }}
        events={[]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    const grid = screen.getByTestId('event-kv')
    expect(grid.children).toHaveLength(2)
    expect(grid.children[0]).toHaveTextContent('Event')
    expect(grid.children[1]).toHaveTextContent('Extra')
    expect(grid.children[1]).toHaveClass('h-full')
    const extra = screen.getByRole('heading', { name: 'Extra' })
    const tags = screen.getByRole('heading', { name: 'Tags' })
    expect(extra.compareDocumentPosition(tags) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('keeps Event and Request as two equal-height columns', () => {
    render(
      <EventDetails
        event={{
          event_id: 'abc',
          timestamp: '2026-11-25T15:38:29Z',
          tags: { level: 'error' },
          exceptions: [],
          payload: { event_id: 'abc' },
          request: { url: 'https://example.test/x' },
        }}
        events={[]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    const grid = screen.getByTestId('event-kv')
    expect(grid.children).toHaveLength(2)
    expect(grid.children[0]).toHaveTextContent('Event')
    expect(grid.children[1]).toHaveTextContent('Request')
    expect(grid.children[0]).toHaveClass('h-full')
    expect(grid.children[1]).toHaveClass('h-full')
  })

  it('spans Event full width when it is the only kv card', () => {
    render(
      <EventDetails
        event={{
          event_id: 'abc',
          timestamp: '2026-11-25T15:38:29Z',
          tags: { level: 'error' },
          exceptions: [],
          payload: { event_id: 'abc' },
        }}
        events={[]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    const grid = screen.getByTestId('event-kv')
    expect(grid.children).toHaveLength(1)
    expect(grid.className).toMatch(/last-child:nth-child\(odd\)/)
    expect(screen.getByRole('heading', { name: 'Tags' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Request' })).not.toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Extra' })).not.toBeInTheDocument()
  })

  it('spans the third kv card when Event, User, and Request are present', () => {
    render(
      <EventDetails
        event={{
          event_id: 'abc',
          timestamp: '2026-11-25T15:38:29Z',
          tags: {},
          exceptions: [],
          payload: { event_id: 'abc' },
          user: { email: 'ada@example.com' },
          request: { url: 'https://example.test/x' },
        }}
        events={[]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    const grid = screen.getByTestId('event-kv')
    expect(grid.children).toHaveLength(3)
    expect(grid.children[0]).toHaveTextContent('Event')
    expect(grid.children[1]).toHaveTextContent('User')
    expect(grid.children[2]).toHaveTextContent('Request')
    expect(grid.className).toMatch(/last-child:nth-child\(odd\)/)
  })

  it('keeps the stack trace closed until it is opened', () => {
    render(
      <EventDetails
        event={{
          ...event,
          exceptions: [
            {
              type: 'System.NullReferenceException',
              value: 'boom',
              frames: [{ filename: 'Index.cshtml.cs', function: 'OnGet', lineno: 22, in_app: true }],
            },
          ],
        }}
        events={[]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    expect(screen.getByRole('button', { name: 'Stack trace' })).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByText('OnGet')).not.toBeInTheDocument()
  })

  it('hides the event pager when there is only one event', () => {
    render(
      <EventDetails
        event={event}
        events={[{ event_id: 'abc', timestamp: '2026-11-25T15:38:29Z', tags: {} }]}
        trend={[]}
        onSelectEvent={() => {}}
        onSelectDate={() => {}}
      />,
    )
    expect(screen.queryByText('1 of 1')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Newest' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Older' })).not.toBeInTheDocument()
  })

  it('navigates events with newest, newer, older, and oldest buttons', async () => {
    const user = userEvent.setup()
    const onSelectEvent = vi.fn()
    render(
      <TooltipProvider>
        <EventDetails
          event={event}
          events={[
            { event_id: 'newer', timestamp: '2026-11-26T00:00:00Z', tags: {} },
            { event_id: 'abc', timestamp: '2026-11-25T15:38:29Z', tags: {} },
            { event_id: 'older', timestamp: '2026-11-24T00:00:00Z', tags: {} },
          ]}
          trend={[]}
          onSelectEvent={onSelectEvent}
          onSelectDate={() => {}}
        />
      </TooltipProvider>,
    )
    expect(screen.getByText('2 of 3')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Oldest' }))
    expect(onSelectEvent).toHaveBeenCalledWith('older')
    await user.click(screen.getByRole('button', { name: 'Newest' }))
    expect(onSelectEvent).toHaveBeenCalledWith('newer')
    await user.click(screen.getByRole('button', { name: 'Older' }))
    expect(onSelectEvent).toHaveBeenCalledWith('older')
    await user.click(screen.getByRole('button', { name: 'Newer' }))
    expect(onSelectEvent).toHaveBeenCalledWith('newer')
  })
})
