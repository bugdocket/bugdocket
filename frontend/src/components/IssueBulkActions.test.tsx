import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IssueBulkActions } from './IssueBulkActions'
import type { Issue } from '@/lib/api'

vi.mock('@/lib/api', () => ({
  api: {
    issueAssignees: vi.fn(),
    projects: vi.fn(),
    patchIssues: vi.fn(),
    deleteIssues: vi.fn(),
    users: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function issue(over: Partial<Issue> = {}): Issue {
  return {
    id: 'i1',
    public_id: 'APP-1',
    status: 'open',
    title: 'boom',
    count: 1,
    count_in_current_release: 1,
    first_seen: '2026-01-01T00:00:00Z',
    last_seen: '2026-01-01T00:00:00Z',
    environments: ['production'],
    handled: false,
    fingerprint: 'fp',
    linear_file: 'unassigned',
    ...over,
  }
}

function renderBulk(issues: Issue[]) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const onApplied = vi.fn()
  const onClear = vi.fn()
  render(
    <QueryClientProvider client={client}>
      <IssueBulkActions issues={issues} onApplied={onApplied} onClear={onClear} />
    </QueryClientProvider>,
  )
  return { onApplied, onClear }
}

async function openActions() {
  await userEvent.click(screen.getByRole('button', { name: 'Actions' }))
}

afterEach(cleanup)

describe('IssueBulkActions', () => {
  beforeEach(() => {
    vi.mocked(api.issueAssignees).mockResolvedValue([{ id: 'p1', name: 'Nick', email: 'n@x' }])
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.patchIssues).mockResolvedValue({ updated: 2, skipped: [], errors: [] })
    vi.mocked(api.deleteIssues).mockResolvedValue({ updated: 2, skipped: [], errors: [] })
    vi.mocked(api.users).mockResolvedValue([])
  })

  it('lists resolve and unmute when the selection is mixed', async () => {
    renderBulk([issue({ status: 'open' }), issue({ id: 'i2', public_id: 'APP-2', status: 'muted' })])
    await openActions()
    expect(screen.getByRole('menuitem', { name: 'Resolve' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Mute' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Unmute' })).toBeInTheDocument()
    expect(screen.queryByRole('menuitem', { name: 'Unresolve' })).not.toBeInTheDocument()
  })

  it('resolves the checked public ids in one request', async () => {
    renderBulk([issue(), issue({ id: 'i2', public_id: 'APP-2' })])
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Resolve' }))
    expect(api.patchIssues).toHaveBeenCalledWith({
      ids: ['APP-1', 'APP-2'],
      status: 'resolved',
    })
  })

  it('archives the checked public ids in one request', async () => {
    renderBulk([issue(), issue({ id: 'i2', public_id: 'APP-2' })])
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Archive' }))
    expect(api.patchIssues).toHaveBeenCalledWith({
      ids: ['APP-1', 'APP-2'],
      status: 'archived',
    })
  })

  it('asks before bulk delete', async () => {
    renderBulk([issue(), issue({ id: 'i2', public_id: 'APP-2' })])
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Delete' }))
    expect(await screen.findByRole('dialog', { name: 'Delete 2 issues?' })).toBeInTheDocument()
    expect(api.deleteIssues).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }))
    expect(api.deleteIssues).toHaveBeenCalledWith(['APP-1', 'APP-2'])
  })
})
