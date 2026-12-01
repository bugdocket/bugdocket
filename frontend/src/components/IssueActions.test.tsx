import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IssueActions } from './IssueActions'
import type { Issue } from '@/lib/api'

vi.mock('@/lib/api', () => ({
  api: {
    issueAssignees: vi.fn(),
    projects: vi.fn(),
    patchIssue: vi.fn(),
    deleteIssue: vi.fn(),
    users: vi.fn(),
    issueLinear: vi.fn(),
    createLinearIssue: vi.fn(),
    updateProject: vi.fn(),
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

function renderActions(current: Issue) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <IssueActions issue={current} />
    </QueryClientProvider>,
  )
}

async function openActions() {
  await userEvent.click(screen.getByRole('button', { name: 'Actions' }))
}

afterEach(cleanup)

describe('IssueActions', () => {
  beforeEach(() => {
    vi.mocked(api.issueAssignees).mockResolvedValue([{ id: 'p1', name: 'Nick', email: 'n@x' }])
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.patchIssue).mockResolvedValue(issue())
    vi.mocked(api.deleteIssue).mockResolvedValue(undefined)
    vi.mocked(api.users).mockResolvedValue([])
  })

  it('keeps resolve, mute, and assign behind Actions', async () => {
    renderActions(issue())
    expect(screen.queryByRole('button', { name: 'Resolve' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Mute' })).not.toBeInTheDocument()
    await openActions()
    expect(screen.getByRole('menuitem', { name: 'Resolve' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Mute' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Assign to person' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Move to project' })).toBeInTheDocument()
  })

  it('opens a person picker from Assign to person', async () => {
    renderActions(issue())
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Assign to person' }))
    expect(await screen.findByRole('dialog', { name: 'Assign to person' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Person' })).toBeInTheDocument()
  })

  it('lists people with name, email, and avatar in the assign picker', async () => {
    HTMLElement.prototype.scrollIntoView = vi.fn()
    vi.mocked(api.issueAssignees).mockResolvedValue([{ id: 'p1', name: 'Jane Doe', email: 'jane@x' }])
    vi.mocked(api.users).mockResolvedValue([
      {
        id: 'p1',
        name: 'Jane Doe',
        email: 'jane@x',
        role: 'member',
        disabled: false,
        has_avatar: false,
        team_ids: [],
        team_names: [],
        created_at: '2026-01-01T00:00:00Z',
      },
    ])
    renderActions(issue())
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Assign to person' }))
    await userEvent.click(await screen.findByRole('combobox', { name: 'Person' }))
    expect(await screen.findByRole('option', { name: 'Jane Doe' })).toBeInTheDocument()
    expect(screen.getByText('jane@x')).toBeInTheDocument()
    expect(screen.getByTitle('Jane Doe')).toHaveTextContent('JD')
  })

  it('opens a project picker from Move to project', async () => {
    renderActions(issue())
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Move to project' }))
    expect(await screen.findByRole('dialog', { name: 'Move to project' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Project' })).toBeInTheDocument()
  })

  it('asks for mute duration, including custom units', async () => {
    renderActions(issue())
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Mute' }))
    expect(await screen.findByRole('dialog', { name: 'Mute issue' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: '1 hour' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: 'Forever' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('radio', { name: 'Custom' }))
    expect(screen.getByRole('spinbutton', { name: 'Amount' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Unit' })).toBeInTheDocument()
  })

  it('resolves immediately from the menu', async () => {
    renderActions(issue())
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Resolve' }))
    expect(api.patchIssue).toHaveBeenCalledWith('APP-1', { status: 'resolved' })
  })

  it('archives immediately from the menu', async () => {
    renderActions(issue())
    await openActions()
    expect(screen.getByRole('menuitem', { name: 'Archive' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Delete' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Archive' }))
    expect(api.patchIssue).toHaveBeenCalledWith('APP-1', { status: 'archived' })
  })

  it('unarchives an archived issue', async () => {
    renderActions(issue({ status: 'archived' }))
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Unarchive' }))
    expect(api.patchIssue).toHaveBeenCalledWith('APP-1', { status: 'open' })
  })

  it('asks before deleting', async () => {
    renderActions(issue())
    await openActions()
    await userEvent.click(screen.getByRole('menuitem', { name: 'Delete' }))
    expect(await screen.findByRole('dialog', { name: 'Delete issue?' })).toBeInTheDocument()
    expect(api.deleteIssue).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }))
    expect(api.deleteIssue).toHaveBeenCalledWith('APP-1')
  })

  it('hides Linear for an unassigned issue', async () => {
    renderActions(issue({ linear_file: 'unassigned' }))
    await openActions()
    expect(screen.queryByRole('menuitem', { name: /Linear/ })).not.toBeInTheDocument()
  })

  it('disables Create Linear issue with the mapping hint', async () => {
    renderActions(issue({ linear_file: 'no_mapping' }))
    await openActions()
    const item = screen.getByRole('menuitem', { name: /Create Linear issue/ })
    expect(item).toHaveAttribute('data-disabled')
    expect(item).toHaveTextContent('Map this project to a Linear project')
  })

  it('does not offer another create while a Linear issue is being filed', async () => {
    renderActions(issue({ linear_file: 'pending' }))
    await openActions()
    const item = screen.getByRole('menuitem', { name: /Create Linear issue/ })
    expect(item).toHaveAttribute('data-disabled')
    expect(item).toHaveTextContent('A Linear issue is already being filed for this one')
  })

  it('offers Create Linear issue when filing is ready', async () => {
    renderActions(issue({ linear_file: 'ready' }))
    await openActions()
    expect(screen.getByRole('menuitem', { name: 'Create Linear issue' })).not.toHaveAttribute('data-disabled')
  })

  it('opens the filed Linear issue instead of creating another', async () => {
    renderActions(
      issue({
        linear_file: 'ready',
        linear_issue_url: 'https://linear.app/acme/issue/APP-1/boom',
      }),
    )
    await openActions()
    const link = screen.getByRole('menuitem', { name: 'Open in Linear' })
    expect(link).toHaveAttribute('href', 'https://linear.app/acme/issue/APP-1/boom')
    expect(screen.queryByRole('menuitem', { name: 'Create Linear issue' })).not.toBeInTheDocument()
  })
})
