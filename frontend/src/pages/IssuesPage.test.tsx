import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IssuesPage } from './IssuesPage'

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@/components/IssueList', () => ({
  IssueList: ({ error }: { error?: Error | null }) => <div>{error ? error.message : 'list'}</div>,
  DEFAULT_PAGE_SIZE: 25,
  DEFAULT_SORT: 'last_seen',
  DEFAULT_ORDER: 'desc',
}))

vi.mock('@/lib/api', () => ({
  api: {
    projects: vi.fn(),
    issues: vi.fn(),
    users: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function renderPage(props?: { project?: string; assignee?: string }) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <IssuesPage {...props} />
    </QueryClientProvider>,
  )
}

describe('IssuesPage filters', () => {
  afterEach(() => cleanup())
  beforeEach(() => {
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.issues).mockResolvedValue({ items: [], total: 0, page: 1, page_size: 25 })
    vi.mocked(api.users).mockResolvedValue([])
  })

  it('shows Clear all while default filters are on, then hides it after a click', async () => {
    renderPage()
    const clear = await screen.findByRole('button', { name: 'Clear all' })
    fireEvent.click(clear)
    expect(screen.queryByRole('button', { name: 'Clear all' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Status' })).toHaveTextContent('All statuses')
    expect(screen.getByRole('button', { name: 'Environment' })).toHaveTextContent('All environments')
  })

  it('applies project and assignee from the dashboard', async () => {
    renderPage({ project: 'unassigned', assignee: 'unassigned' })
    const project = await screen.findByRole('button', { name: 'Project' })
    expect(project).toHaveTextContent('Unassigned')
    expect(screen.getByRole('button', { name: 'Assignee' })).toHaveTextContent('Unassigned')
    expect(api.issues).toHaveBeenCalledWith(
      ['open'],
      ['production'],
      ['unassigned'],
      ['unassigned'],
      1,
      25,
      '',
      'last_seen',
      'desc',
    )
  })

  it('sends q after the search box debounce', async () => {
    renderPage()
    const input = await screen.findByRole('textbox', { name: 'Search issues' })
    fireEvent.change(input, { target: { value: 'APP-1' } })
    expect(api.issues).not.toHaveBeenCalledWith(
      ['open'],
      ['production'],
      [],
      [],
      1,
      25,
      'APP-1',
      'last_seen',
      'desc',
    )
    await waitFor(() =>
      expect(api.issues).toHaveBeenCalledWith(
        ['open'],
        ['production'],
        [],
        [],
        1,
        25,
        'APP-1',
        'last_seen',
        'desc',
      ),
    )
  })

  it('clears the search box from the remove button', async () => {
    renderPage()
    const input = await screen.findByRole('textbox', { name: 'Search issues' })
    expect(screen.queryByRole('button', { name: 'Clear search' })).not.toBeInTheDocument()
    fireEvent.change(input, { target: { value: 'APP-1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Clear search' }))
    expect(input).toHaveValue('')
    expect(screen.queryByRole('button', { name: 'Clear search' })).not.toBeInTheDocument()
    await waitFor(() =>
      expect(api.issues).toHaveBeenCalledWith(
        ['open'],
        ['production'],
        [],
        [],
        1,
        25,
        '',
        'last_seen',
        'desc',
      ),
    )
  })

  it('shows a fetch failure instead of an empty list', async () => {
    vi.mocked(api.issues).mockRejectedValue(new Error('internal error'))
    renderPage()
    expect(await screen.findByText('internal error')).toBeInTheDocument()
    expect(screen.queryByText('list')).not.toBeInTheDocument()
  })
})

