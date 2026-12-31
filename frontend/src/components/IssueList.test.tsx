import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Issue } from '@/lib/api'
import { TooltipProvider } from '@/components/ui/tooltip'
import { IssueList, projectKeyFromPath } from './IssueList'

const { navigate, mobile } = vi.hoisted(() => ({
  navigate: vi.fn(),
  mobile: { value: false },
}))

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  useRouterState: ({ select }: { select: (s: { location: { pathname: string } }) => unknown }) =>
    select({ location: { pathname: '/issues' } }),
}))

vi.mock('@/components/IssueInspector', () => ({
  IssueInspector: () => <aside>inspector</aside>,
}))

vi.mock('@/hooks/use-mobile', () => ({
  useIsMobile: () => mobile.value,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    patchIssues: vi.fn(),
    patchIssue: vi.fn(),
    deleteIssue: vi.fn(),
    issueAssignees: vi.fn(),
    issueLinear: vi.fn(),
    createLinearIssue: vi.fn(),
    updateProject: vi.fn(),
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

afterEach(() => {
  cleanup()
  mobile.value = false
})

beforeEach(() => {
  navigate.mockReset()
  vi.mocked(api.users).mockResolvedValue([])
  vi.mocked(api.bootstrap).mockResolvedValue({
    needs_setup: false,
    needs_onboarding: false,
    version: 'dev',
    linear_poll_interval_ms: 30_000,
    user: {
      id: 'u1',
      organisation_id: 'o1',
      email: 'owner@example.com',
      name: 'Owner',
      role: 'owner',
      has_avatar: false,
      issue_preview: true,
    },
  })
  vi.mocked(api.issueAssignees).mockResolvedValue([])
  vi.mocked(api.projects).mockResolvedValue([])
  vi.mocked(api.patchIssue).mockImplementation(async (_id, body) => issue(1, body as Partial<Issue>))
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

  it('does not show row Actions while the preview is on', () => {
    renderList({ issues: [issue(1)] })
    expect(screen.queryByRole('button', { name: 'Actions for APP-1' })).not.toBeInTheDocument()
  })
})

describe('IssueList preview off', () => {
  beforeEach(() => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
    needs_onboarding: false,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
      user: {
        id: 'u1',
        organisation_id: 'o1',
        email: 'owner@example.com',
        name: 'Owner',
        role: 'owner',
        has_avatar: false,
        issue_preview: false,
      },
    })
  })

  it('opens the issue when a row is clicked', async () => {
    renderList({ issues: [issue(1), issue(2)] })
    expect(await screen.findByRole('button', { name: 'Actions for APP-1' })).toBeInTheDocument()
    fireEvent.click(screen.getByText('boom 2'))
    expect(navigate).toHaveBeenCalledWith({
      to: '/issues/$id',
      params: { id: 'APP-2' },
      state: undefined,
    })
    expect(screen.queryByText('inspector')).not.toBeInTheDocument()
  })

  it('does not open the issue when a row checkbox is clicked', async () => {
    renderList({ issues: [issue(1), issue(2)] })
    expect(await screen.findByRole('button', { name: 'Actions for APP-2' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select APP-2' }))
    expect(navigate).not.toHaveBeenCalled()
    expect(screen.getByText('1 selected')).toBeInTheDocument()
  })

  it('resolves from row Actions without opening the issue', async () => {
    renderList({ issues: [issue(1)] })
    await userEvent.click(await screen.findByRole('button', { name: 'Actions for APP-1' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Resolve' }))
    expect(api.patchIssue).toHaveBeenCalledWith('APP-1', { status: 'resolved' })
    expect(navigate).not.toHaveBeenCalled()
    expect(screen.queryByText('inspector')).not.toBeInTheDocument()
  })

  it('mutes from row Actions without opening the issue', async () => {
    renderList({ issues: [issue(1)] })
    await userEvent.click(await screen.findByRole('button', { name: 'Actions for APP-1' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Mute' }))
    expect(await screen.findByRole('dialog', { name: 'Mute issue' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('radio', { name: 'Forever' }))
    fireEvent.click(screen.getByRole('button', { name: 'Mute' }))
    await waitFor(() =>
      expect(api.patchIssue).toHaveBeenCalledWith('APP-1', { status: 'muted', muted_until: null }),
    )
    expect(navigate).not.toHaveBeenCalled()
  })
})

describe('IssueList mobile', () => {
  it('shows row Actions and opens the issue', async () => {
    mobile.value = true
    renderList({ issues: [issue(1)] })
    expect(await screen.findByRole('button', { name: 'Actions for APP-1' })).toBeInTheDocument()
    fireEvent.click(screen.getByText('boom 1'))
    expect(navigate).toHaveBeenCalledWith({
      to: '/issues/$id',
      params: { id: 'APP-1' },
      state: undefined,
    })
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

  it('shows a fetch failure instead of an empty list', () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <TooltipProvider>
          <IssueList empty="No issues yet." error={new Error('internal error')} />
        </TooltipProvider>
      </QueryClientProvider>,
    )
    expect(screen.getByText('internal error')).toBeInTheDocument()
    expect(screen.queryByText('No issues yet.')).not.toBeInTheDocument()
  })

  it('keeps previous rows and shows a banner when a refresh fails', () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <TooltipProvider>
          <IssueList issues={[issue(1)]} total={1} empty="No issues yet." error={new Error('internal error')} />
        </TooltipProvider>
      </QueryClientProvider>,
    )
    expect(screen.getByText('boom 1')).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('internal error')
  })
})
