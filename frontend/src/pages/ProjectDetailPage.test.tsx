import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ProjectDetailPage } from './ProjectDetailPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    projects: vi.fn(),
    teams: vi.fn(),
    updateProject: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const project = {
  id: 'p1',
  name: 'App',
  slug: 'app',
  key: 'APP',
  team_id: 't1',
  team_name: 'Engineering',
  is_default: false,
  archived: false,
  open_count: 1,
  slack_channel_id: '#app-alerts',
  slack_quiet_environments: ['staging'],
  slack_notify_resolved: true,
  slack_notify_assigned: null,
  slack_notify_muted: null,
  slack_notify_commented: null,
  linear_project_id: 'checkout',
  linear_project_name: 'Checkout',
  linear_sync_comments: null,
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('ProjectDetailPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
      user: {
        id: 'u1',
        organisation_id: 'o1',
        name: 'Nick',
        email: 'n@x',
        role: 'owner',
        has_avatar: false,
        issue_preview: true,
      },
    })
    vi.mocked(api.projects).mockResolvedValue([project])
    vi.mocked(api.teams).mockResolvedValue([
      {
        id: 't1',
        name: 'Engineering',
        slug: 'engineering',
        linear_team_id: null,
        linear_team_name: null,
        archived: false,
        member_count: 1,
        project_count: 1,
      },
    ])
    vi.mocked(api.updateProject).mockResolvedValue(project)
  })

  it('edits the name and team and leaves Linear and Slack in place', async () => {
    render(wrap(<ProjectDetailPage projectKey="APP" />))
    expect(await screen.findByRole('heading', { name: 'Project settings' })).toBeInTheDocument()
    expect(screen.queryByRole('combobox', { name: 'Linear project' })).not.toBeInTheDocument()
    fireEvent.change(screen.getByDisplayValue('App'), { target: { value: 'Application' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateProject).toHaveBeenCalledWith('p1', {
        name: 'Application',
        team_id: 't1',
        slack_channel_id: '#app-alerts',
        slack_quiet_environments: ['staging'],
        slack_notify_resolved: true,
        slack_notify_assigned: null,
        slack_notify_muted: null,
        slack_notify_commented: null,
        slack_message_fields: null,
        linear_project_id: 'checkout',
        linear_sync_comments: null,
      }),
    )
    await waitFor(() =>
      expect(navigate).toHaveBeenCalledWith({ to: '/projects/$key/detail', params: { key: 'APP' } }),
    )
  })

  it('returns to the project hub', async () => {
    render(wrap(<ProjectDetailPage projectKey="APP" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/projects/$key/detail', params: { key: 'APP' } })
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.updateProject).mockRejectedValue(new Error('name is required'))
    render(wrap(<ProjectDetailPage projectKey="APP" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByText('name is required')).toBeInTheDocument()
    expect(navigate).not.toHaveBeenCalled()
  })

  it('stretches the form across the page', async () => {
    render(wrap(<ProjectDetailPage projectKey="APP" />))
    const heading = await screen.findByRole('heading', { name: 'Project settings' })
    expect(heading.nextElementSibling?.className).not.toMatch(/max-w-/)
  })

  it('shows a load failure separately from not found', async () => {
    vi.mocked(api.projects).mockRejectedValue(new Error('internal error'))
    render(wrap(<ProjectDetailPage projectKey="APP" />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
  })
})
