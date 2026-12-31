import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Project } from '@/lib/api'
import { ProjectSlackPage } from './ProjectSlackPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    projects: vi.fn(),
    org: vi.fn(),
    updateProject: vi.fn(),
    slackChannels: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const project: Project = {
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
  slack_quiet_environments: ['staging', 'test'],
  slack_notify_resolved: null,
  slack_notify_assigned: null,
  slack_notify_muted: null,
  slack_notify_commented: null,
  slack_message_fields: null,
  linear_project_id: null,
  linear_project_name: null,
  linear_sync_comments: null,
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('ProjectSlackPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    project.slack_message_fields = null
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
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
      default_project_id: null,
      slack_bot_token: 'xoxb-secret',
      slack_channel_id: '#alerts',
      slack_notify_resolved: true,
      slack_notify_assigned: false,
      slack_notify_muted: true,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'count'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: null,
      linear_team_id: null,
      linear_team_name: null,
    })
    vi.mocked(api.updateProject).mockResolvedValue(project)
    vi.mocked(api.slackChannels).mockResolvedValue([
      { id: 'C1', name: 'alerts' },
      { id: 'C2', name: 'app-alerts' },
    ])
  })

  it('shows the organisation Slack defaults when the project inherits them', async () => {
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    expect(await screen.findByPlaceholderText('Use organisation default (#alerts)')).toBeInTheDocument()
    expect(screen.getByText('Channel id or #name. Leave empty to use the organisation default, #alerts.')).toBeInTheDocument()
    await waitFor(() => expect(api.slackChannels).toHaveBeenCalled())
    expect(document.querySelector('#slack-project-channels option[value="#app-alerts"]')).toBeTruthy()
    expect(screen.getByRole('combobox', { name: 'Notify when resolved or reopened' })).toHaveTextContent(
      'Use organisation default (On)',
    )
    expect(screen.getByRole('combobox', { name: 'Notify when assigned or unassigned' })).toHaveTextContent(
      'Use organisation default (Off)',
    )
    expect(screen.getByRole('combobox', { name: 'Notify when muted or unmuted' })).toHaveTextContent(
      'Use organisation default (On)',
    )
    expect(screen.getByRole('combobox', { name: 'Notify when a comment is added or edited' })).toHaveTextContent(
      'Use organisation default (Off)',
    )
  })

  it('says when the organisation has no default Slack channel', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
      default_project_id: null,
      slack_bot_token: 'xoxb-secret',
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'count'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: null,
      linear_team_id: null,
      linear_team_name: null,
    })
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    expect(
      await screen.findByText(
        'Channel id or #name. Leave empty to use the organisation default. Set a default channel in organisation Slack settings.',
      ),
    ).toBeInTheDocument()
    expect(screen.getByPlaceholderText('use organisation default')).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Notify when resolved or reopened' })).toHaveTextContent(
      'Use organisation default (Off)',
    )
  })

  it('saves inherit as an empty channel and null notify flags', async () => {
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    expect(await screen.findByPlaceholderText('Use organisation default (#alerts)')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateProject).toHaveBeenCalledWith(
        'p1',
        expect.objectContaining({
          slack_channel_id: '',
          slack_notify_resolved: null,
          slack_notify_assigned: null,
          slack_notify_muted: null,
          slack_notify_commented: null,
          slack_message_fields: null,
        }),
      ),
    )
  })

  it('inherits organisation message fields until the project overrides them', async () => {
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    expect(await screen.findByRole('combobox', { name: 'Slack message fields' })).toHaveTextContent(
      'Use organisation default',
    )
    expect(screen.queryByRole('checkbox', { name: 'Title' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateProject).toHaveBeenCalledWith(
        'p1',
        expect.objectContaining({ slack_message_fields: null }),
      ),
    )
  })

  it('saves a custom field list for the project', async () => {
    project.slack_message_fields = ['title', 'team', 'count']
    vi.mocked(api.projects).mockResolvedValue([project])
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    expect(await screen.findByRole('combobox', { name: 'Slack message fields' })).toHaveTextContent(
      'Custom for this project',
    )
    fireEvent.click(screen.getByRole('checkbox', { name: 'Title' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateProject).toHaveBeenCalledWith(
        'p1',
        expect.objectContaining({ slack_message_fields: ['team', 'count'] }),
      ),
    )
  })

  it('returns to the project notifications list after a successful save', async () => {
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(navigate).toHaveBeenCalledWith({
        to: '/projects/$key/detail/notifications',
        params: { key: 'APP' },
      }),
    )
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.updateProject).mockRejectedValue(new Error('channel is invalid'))
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByText('channel is invalid')).toBeInTheDocument()
    expect(navigate).not.toHaveBeenCalled()
  })

  it('stretches the form across the page', async () => {
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    const heading = await screen.findByRole('heading', { name: 'Slack' })
    expect(heading.nextElementSibling?.className).not.toMatch(/max-w-/)
  })
})
