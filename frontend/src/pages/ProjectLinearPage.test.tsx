import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ProjectLinearPage } from './ProjectLinearPage'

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
    org: vi.fn(),
    linearProjects: vi.fn(),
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
  slack_channel_id: null,
  slack_quiet_environments: [] as string[],
  slack_notify_resolved: null,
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

describe('ProjectLinearPage', () => {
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
    vi.mocked(api.linearProjects).mockResolvedValue([
      { id: 'checkout', name: 'Checkout' },
      { id: 'billing', name: 'Billing' },
    ])
  })

  it('is disabled until a Linear team is effective', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: null,
      linear_team_id: null,
      linear_team_name: null,
    })
    render(wrap(<ProjectLinearPage projectKey="APP" />))
    const picker = await screen.findByRole('combobox', { name: 'Linear project' })
    expect(picker).toBeDisabled()
    expect(screen.getByText('Set a Linear team on the organisation or on this team first.')).toBeInTheDocument()
    expect(api.linearProjects).not.toHaveBeenCalled()
  })

  it('lists Linear projects on the effective team', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: 'lin_api_e2e',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    render(wrap(<ProjectLinearPage projectKey="APP" />))
    expect(await screen.findByText(/Filed to the Linear team Engineering/)).toBeInTheDocument()
    const picker = screen.getByRole('combobox', { name: 'Linear project' })
    expect(picker).toBeEnabled()
    expect(picker).toHaveTextContent('Checkout')
    expect(api.linearProjects).toHaveBeenCalledWith('eng')
    expect(screen.getByRole('combobox', { name: 'Copy comments to Linear' })).toHaveTextContent(
      'Use organisation default (Off)',
    )
  })

  it('returns to the project integrations list after a successful save', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: 'lin_api_e2e',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    vi.mocked(api.updateProject).mockResolvedValue(project)
    render(wrap(<ProjectLinearPage projectKey="APP" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(navigate).toHaveBeenCalledWith({
        to: '/projects/$key/detail/integrations',
        params: { key: 'APP' },
      }),
    )
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: 'lin_api_e2e',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    vi.mocked(api.updateProject).mockRejectedValue(new Error('project mapping failed'))
    render(wrap(<ProjectLinearPage projectKey="APP" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByText('project mapping failed')).toBeInTheDocument()
    expect(navigate).not.toHaveBeenCalled()
  })

  it('stretches the form across the page', async () => {
    render(wrap(<ProjectLinearPage projectKey="APP" />))
    const heading = await screen.findByRole('heading', { name: 'Linear' })
    expect(heading.nextElementSibling?.className).not.toMatch(/max-w-/)
  })
})
