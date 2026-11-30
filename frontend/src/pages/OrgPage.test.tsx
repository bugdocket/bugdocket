import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { OrgPage } from './OrgPage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    org: vi.fn(),
    projects: vi.fn(),
    updateOrg: vi.fn(),
    linearTeams: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('OrgPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      linear_api_key: null,
      linear_team_id: null,
      linear_team_name: null,
    })
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.linearTeams).mockResolvedValue([
      { id: 'eng', name: 'Engineering' },
      { id: 'plat', name: 'Platform' },
    ])
  })

  it('lets you show and hide the Linear API key', async () => {
    render(wrap(<OrgPage />))
    expect(await screen.findByRole('heading', { name: 'Organisation' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    const linear = await screen.findByPlaceholderText('lin_api_…')
    fireEvent.change(linear, { target: { value: 'lin_api_secret' } })
    expect(linear).toHaveAttribute('type', 'password')
    fireEvent.click(screen.getByRole('button', { name: 'Show Linear API key' }))
    expect(linear).toHaveAttribute('type', 'text')
    expect(linear).toHaveValue('lin_api_secret')
    fireEvent.click(screen.getByRole('button', { name: 'Hide Linear API key' }))
    expect(linear).toHaveAttribute('type', 'password')
  })

  it('keeps the default Linear team disabled until a key is saved', async () => {
    render(wrap(<OrgPage />))
    const team = await screen.findByRole('combobox', { name: 'Default Linear team' })
    expect(team).toBeDisabled()
    expect(api.linearTeams).not.toHaveBeenCalled()
  })

  it('asks for a save before refreshing teams after the key changes', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      linear_api_key: 'lin_api_saved',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    render(wrap(<OrgPage />))
    await waitFor(() => expect(screen.getByRole('combobox', { name: 'Default Linear team' })).toBeEnabled())
    const team = screen.getByRole('combobox', { name: 'Default Linear team' })
    expect(team).toHaveTextContent('Engineering')
    fireEvent.change(screen.getByPlaceholderText('lin_api_…'), { target: { value: 'lin_api_new' } })
    expect(team).toBeDisabled()
    expect(screen.getByText('Save the key to refresh teams.')).toBeInTheDocument()
  })
})
