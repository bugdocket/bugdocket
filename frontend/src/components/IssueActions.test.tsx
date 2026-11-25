import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { IssueActions } from './IssueActions'
import type { Issue } from '@/lib/api'

vi.mock('@/lib/api', () => ({
  api: {
    issueAssignees: vi.fn(),
    projects: vi.fn(),
    issueAction: vi.fn(),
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

function openActions() {
  fireEvent.click(screen.getByRole('button', { name: 'Actions' }))
}

describe('IssueActions', () => {
  beforeEach(() => {
    vi.mocked(api.issueAssignees).mockResolvedValue([{ id: 'p1', name: 'Nick', email: 'n@x' }])
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.issueAction).mockResolvedValue(issue())
  })

  it('keeps resolve, mute, and assign behind Actions', () => {
    renderActions(issue())
    expect(screen.queryByRole('button', { name: 'Resolve' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Mute' })).not.toBeInTheDocument()
    openActions()
    expect(screen.getByRole('menuitem', { name: 'Resolve' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Mute' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Assign to person' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Move to project' })).toBeInTheDocument()
  })

  it('opens a person picker from Assign to person', async () => {
    renderActions(issue())
    openActions()
    fireEvent.click(screen.getByRole('menuitem', { name: 'Assign to person' }))
    expect(await screen.findByRole('dialog', { name: 'Assign to person' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Person' })).toBeInTheDocument()
  })

  it('opens a project picker from Move to project', async () => {
    renderActions(issue())
    openActions()
    fireEvent.click(screen.getByRole('menuitem', { name: 'Move to project' }))
    expect(await screen.findByRole('dialog', { name: 'Move to project' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Project' })).toBeInTheDocument()
  })

  it('asks for mute duration, including custom units', async () => {
    renderActions(issue())
    openActions()
    fireEvent.click(screen.getByRole('menuitem', { name: 'Mute' }))
    expect(await screen.findByRole('dialog', { name: 'Mute issue' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: '1 hour' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: 'Forever' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('radio', { name: 'Custom' }))
    expect(screen.getByRole('spinbutton', { name: 'Amount' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Unit' })).toBeInTheDocument()
  })

  it('resolves immediately from the menu', () => {
    renderActions(issue())
    openActions()
    fireEvent.click(screen.getByRole('menuitem', { name: 'Resolve' }))
    expect(api.issueAction).toHaveBeenCalledWith('APP-1', { action: 'resolve' })
  })
})
