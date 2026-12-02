import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Issue } from '@/lib/api'
import { TooltipProvider } from '@/components/ui/tooltip'
import { IssueList, projectKeyFromPath } from './IssueList'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => () => {},
  useRouterState: ({ select }: { select: (s: { location: { pathname: string } }) => unknown }) =>
    select({ location: { pathname: '/issues' } }),
}))

vi.mock('@/components/IssueInspector', () => ({
  IssueInspector: () => <aside>inspector</aside>,
}))

vi.mock('@/hooks/use-mobile', () => ({
  useIsMobile: () => false,
}))

vi.mock('@/lib/api', () => ({
  api: {
    patchIssues: vi.fn(),
    issueAssignees: vi.fn(),
    projects: vi.fn(),
    users: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function issue(n: number, over: Partial<Issue> = {}): Issue {
  return {
    id: `i${n}`,
    public_id: `APP-${n}`,
    status: 'open',
    title: `boom ${n}`,
    count: 1,
    count_in_current_release: 1,
    first_seen: '2026-01-01T00:00:00Z',
    last_seen: '2026-01-01T00:00:00Z',
    environments: ['production'],
    handled: false,
    fingerprint: `fp${n}`,
    linear_file: 'unassigned',
    ...over,
  }
}

function List(over: {
  issues?: Issue[]
  total?: number
  page?: number
  pageSize?: number
  sort?: string
  order?: string
  onPageChange?: (page: number) => void
  onPageSizeChange?: (pageSize: number) => void
  onSortChange?: (sort: string, order: string) => void
}) {
  return (
    <IssueList
      issues={over.issues ?? [issue(1)]}
      total={over.total ?? over.issues?.length ?? 1}
      page={over.page ?? 1}
      pageSize={over.pageSize ?? 25}
      sort={over.sort}
      order={over.order}
      onPageChange={over.onPageChange}
      onPageSizeChange={over.onPageSizeChange}
      onSortChange={over.onSortChange}
      empty="none"
    />
  )
}

function renderList(
  over: {
    issues?: Issue[]
    total?: number
    page?: number
    pageSize?: number
    sort?: string
    order?: string
    onPageChange?: (page: number) => void
    onPageSizeChange?: (pageSize: number) => void
    onSortChange?: (sort: string, order: string) => void
  } = {},
) {
  const onPageChange = over.onPageChange ?? vi.fn()
  const onPageSizeChange = over.onPageSizeChange ?? vi.fn()
  const onSortChange = over.onSortChange ?? vi.fn()
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const props = { ...over, onPageChange, onPageSizeChange, onSortChange }
  const view = render(
    <QueryClientProvider client={client}>
      <TooltipProvider>
        <List {...props} />
      </TooltipProvider>
    </QueryClientProvider>,
  )
  return {
    onPageChange,
    onPageSizeChange,
    onSortChange,
    rerender: (next: typeof over) =>
      view.rerender(
        <QueryClientProvider client={client}>
          <TooltipProvider>
            <List
              {...props}
              {...next}
              onPageChange={onPageChange}
              onPageSizeChange={onPageSizeChange}
              onSortChange={onSortChange}
            />
          </TooltipProvider>
        </QueryClientProvider>,
      ),
  }
}

afterEach(cleanup)

beforeEach(() => {
  vi.mocked(api.users).mockResolvedValue([])
})

describe('projectKeyFromPath', () => {
  it('reads the project key from a project issues URL', () => {
    expect(projectKeyFromPath('/projects/PRD')).toBe('PRD')
  })

  it('ignores other project and issues URLs', () => {
    expect(projectKeyFromPath('/projects')).toBeUndefined()
    expect(projectKeyFromPath('/projects/PRD/detail')).toBeUndefined()
    expect(projectKeyFromPath('/issues')).toBeUndefined()
    expect(projectKeyFromPath('/issues/PRD-1')).toBeUndefined()
  })
})

describe('IssueList selection', () => {
  it('does not show a preview until a row is clicked', () => {
    renderList({ issues: [issue(1), issue(2)] })
    expect(screen.queryByText('inspector')).not.toBeInTheDocument()
  })

  it('shows the preview after a row is clicked', () => {
    renderList({ issues: [issue(1), issue(2)] })
    fireEvent.click(screen.getByText('boom 2'))
    expect(screen.getByText('inspector')).toBeInTheDocument()
  })

  it('hides the preview when the selected row is clicked again', () => {
    renderList({ issues: [issue(1), issue(2)] })
    fireEvent.click(screen.getByText('boom 1'))
    expect(screen.getByText('inspector')).toBeInTheDocument()
    fireEvent.click(screen.getByText('boom 1'))
    expect(screen.queryByText('inspector')).not.toBeInTheDocument()
  })
})

describe('IssueList bulk selection', () => {
  it('does not open the preview when a row checkbox is clicked', () => {
    renderList({ issues: [issue(1), issue(2)] })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select APP-2' }))
    expect(screen.queryByText('inspector')).not.toBeInTheDocument()
    expect(screen.getByText('1 selected')).toBeInTheDocument()
  })

  it('selects every row on this page from the header checkbox', () => {
    renderList({ issues: [issue(1), issue(2)] })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select all on this page' }))
    expect(screen.getByText('2 selected')).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Select APP-1' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Select APP-2' })).toBeChecked()
  })

  it('clears the selection', () => {
    renderList({ issues: [issue(1), issue(2)] })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select APP-1' }))
    fireEvent.click(screen.getByRole('button', { name: 'Clear' }))
    expect(screen.queryByText('1 selected')).not.toBeInTheDocument()
  })

  it('keeps selection when the page changes and can add more', () => {
    const { rerender } = renderList({
      issues: [issue(1), issue(2)],
      page: 1,
      pageSize: 2,
      total: 4,
    })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select APP-1' }))
    rerender({ issues: [issue(3), issue(4)], page: 2, pageSize: 2, total: 4 })
    expect(screen.getByText('1 selected')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select APP-3' }))
    expect(screen.getByText('2 selected')).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Select APP-3' })).toBeChecked()
  })

  it('unchecks only this page from select-all', () => {
    const { rerender } = renderList({
      issues: [issue(1), issue(2)],
      page: 1,
      pageSize: 2,
      total: 4,
    })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select all on this page' }))
    rerender({ issues: [issue(3), issue(4)], page: 2, pageSize: 2, total: 4 })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select all on this page' }))
    expect(screen.getByText('4 selected')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select all on this page' }))
    expect(screen.getByText('2 selected')).toBeInTheDocument()
  })

  it('applies an action to ids from more than one page', async () => {
    vi.mocked(api.patchIssues).mockResolvedValue({ updated: 2, skipped: [], errors: [] })
    const { rerender } = renderList({
      issues: [issue(1), issue(2)],
      page: 1,
      pageSize: 2,
      total: 4,
    })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select APP-1' }))
    rerender({ issues: [issue(3), issue(4)], page: 2, pageSize: 2, total: 4 })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select APP-3' }))
    await userEvent.click(screen.getByRole('button', { name: 'Actions' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Resolve' }))
    expect(api.patchIssues).toHaveBeenCalledWith({
      ids: ['APP-1', 'APP-3'],
      status: 'resolved',
    })
  })
})

describe('IssueList assignee', () => {
  it('shows the assignee from the users directory', async () => {
    vi.mocked(api.users).mockResolvedValue([
      {
        id: 'u1',
        name: 'Jane Doe',
        email: 'jane@example.com',
        role: 'member',
        disabled: false,
        has_avatar: false,
        team_ids: [],
        team_names: [],
        created_at: '2026-01-01T00:00:00Z',
      },
    ])
    renderList({ issues: [issue(1, { assignee_id: 'u1' })] })
    expect(await screen.findByTitle('Jane Doe')).toBeInTheDocument()
  })
})

describe('IssueList headers', () => {
  it('renders sortable column headers', () => {
    renderList()
    expect(screen.getByRole('columnheader', { name: 'ID' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Title' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Status' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Count' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Last seen' })).toHaveAttribute('aria-sort', 'descending')
  })

  it('asks to sort by count descending on the first click', () => {
    const { onSortChange } = renderList()
    fireEvent.click(screen.getByRole('button', { name: 'Count' }))
    expect(onSortChange).toHaveBeenCalledWith('count', 'desc')
  })

  it('toggles the active column from desc to asc', () => {
    const { onSortChange } = renderList({ sort: 'count', order: 'desc' })
    fireEvent.click(screen.getByRole('button', { name: 'Count' }))
    expect(onSortChange).toHaveBeenCalledWith('count', 'asc')
  })
})

describe('IssueList pagination', () => {
  it('shows the count, page label, and rows-per-page control', () => {
    renderList({ issues: Array.from({ length: 25 }, (_, i) => issue(i + 1)), total: 30, page: 1 })
    expect(screen.getByText('1–25 of 30')).toBeInTheDocument()
    expect(screen.getByText('Page 1 of 2')).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Rows per page' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Go to first page' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Go to previous page' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Go to next page' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Go to last page' })).toBeEnabled()
  })

  it('asks for the next page', () => {
    const { onPageChange } = renderList({
      issues: Array.from({ length: 25 }, (_, i) => issue(i + 1)),
      total: 30,
      page: 1,
    })
    fireEvent.click(screen.getByRole('button', { name: 'Go to next page' }))
    expect(onPageChange).toHaveBeenCalledWith(2)
  })

  it('asks for the last page', () => {
    const { onPageChange } = renderList({
      issues: Array.from({ length: 25 }, (_, i) => issue(i + 1)),
      total: 30,
      page: 1,
    })
    fireEvent.click(screen.getByRole('button', { name: 'Go to last page' }))
    expect(onPageChange).toHaveBeenCalledWith(2)
  })

  it('shows the last page count', () => {
    renderList({ issues: Array.from({ length: 5 }, (_, i) => issue(i + 26)), total: 30, page: 2 })
    expect(screen.getByText('26–30 of 30')).toBeInTheDocument()
    expect(screen.getByText('Page 2 of 2')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Go to next page' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Go to last page' })).toBeDisabled()
  })
})
