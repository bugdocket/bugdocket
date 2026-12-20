import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ProjectSlackPage } from './ProjectSlackPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => vi.fn(),
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    projects: vi.fn(),
    org: vi.fn(),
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
  slack_quiet_environments: ['staging', 'test'] as string[],
  slack_notify_resolved: null,
  slack_notify_assigned: null,
  slack_notify_muted: null,
  linear_project_id: null,
  linear_project_name: null,
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('ProjectSlackPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      version: 'dev',
      user: {
        id: 'u1',
        organisation_id: 'o1',
        name: 'Nick',
        email: 'n@x',
        role: 'owner',
        has_avatar: false,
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
      linear_api_key: null,
      linear_team_id: null,
      linear_team_name: null,
    })
  })

  it('shows the organisation Slack defaults when the project inherits them', async () => {
    render(wrap(<ProjectSlackPage projectKey="APP" />))
    expect(await screen.findByPlaceholderText('Use organisation default (#alerts)')).toBeInTheDocument()
    expect(screen.getByText('Channel id or #name. Leave empty to use the organisation default, #alerts.')).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Notify when resolved or reopened' })).toHaveTextContent(
      'Use organisation default (On)',
    )
    expect(screen.getByRole('combobox', { name: 'Notify when assigned or unassigned' })).toHaveTextContent(
      'Use organisation default (Off)',
    )
    expect(screen.getByRole('combobox', { name: 'Notify when muted or unmuted' })).toHaveTextContent(
      'Use organisation default (On)',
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
    vi.mocked(api.updateProject).mockResolvedValue(project)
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
        }),
      ),
    )
  })
})
