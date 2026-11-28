import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { EventDetails } from './EventDetails'
import type { IssueEventDetail } from '@/lib/api'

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

  it('shows the raw event as a collapsible tree with the first level open', () => {
    render(
      <EventDetails event={event} events={[]} trend={[]} onSelectEvent={() => {}} onSelectDate={() => {}} />,
    )
    fireEvent.click(screen.getByText('Raw event'))
    expect(screen.getByText('sku:')).toBeInTheDocument()
    expect(screen.queryByText('deep:')).not.toBeInTheDocument()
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

  it('keeps the stack trace collapsed by default', () => {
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
    expect(screen.getByText('Stack trace').closest('details')).not.toHaveAttribute('open')
  })
})
