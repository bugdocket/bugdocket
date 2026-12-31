import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SetupPage } from './SetupPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    setup: vi.fn(),
    setOnboardingStep: vi.fn(),
    completeOnboarding: vi.fn(),
    ingestKeys: vi.fn(),
    teams: vi.fn(),
    projects: vi.fn(),
    routingRules: vi.fn(),
    invites: vi.fn(),
    org: vi.fn(),
    createInvite: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

const owner = {
  id: 'u1',
  organisation_id: 'o1',
  email: 'admin@bugdocket',
  name: 'Owner',
  role: 'owner' as const,
  has_avatar: false,
  issue_preview: true,
}

describe('SetupPage', () => {
  afterEach(() => {
    cleanup()
    sessionStorage.clear()
  })

  beforeEach(() => {
    navigate.mockReset()
    sessionStorage.clear()
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: true,
      needs_onboarding: false,
      user: owner,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    vi.mocked(api.setup).mockImplementation(async () => {
      vi.mocked(api.bootstrap).mockResolvedValue({
        needs_setup: false,
        needs_onboarding: true,
        onboarding_step: 'dsn',
        user: owner,
        version: 'dev',
        linear_poll_interval_ms: 30_000,
      })
      return {
        dsn: 'http://pub:sec@127.0.0.1:8080/1',
        project_key: 'APP',
        user: owner,
      }
    })
    vi.mocked(api.setOnboardingStep).mockImplementation(async (step) => {
      vi.mocked(api.bootstrap).mockResolvedValue({
        needs_setup: false,
        needs_onboarding: true,
        onboarding_step: step,
        user: owner,
        version: 'dev',
        linear_poll_interval_ms: 30_000,
      })
      return { ok: true, step }
    })
    vi.mocked(api.completeOnboarding).mockResolvedValue({ ok: true })
    vi.mocked(api.ingestKeys).mockResolvedValue([])
    vi.mocked(api.teams).mockResolvedValue([
      { id: 't1', name: 'Engineering', slug: 'engineering', archived: false, member_count: 1, project_count: 1 },
    ])
    vi.mocked(api.projects).mockResolvedValue([
      {
        id: 'p1',
        name: 'App',
        slug: 'app',
        key: 'APP',
        team_id: 't1',
        team_name: 'Engineering',
        is_default: true,
        archived: false,
        open_count: 0,
        slack_quiet_environments: [],
      },
    ])
    vi.mocked(api.routingRules).mockResolvedValue([])
    vi.mocked(api.invites).mockResolvedValue([])
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: [],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
    })
  })

  it('rejects mismatched passwords without calling the API', async () => {
    const { container } = render(wrap(<SetupPage />))
    await screen.findByRole('heading', { name: 'You' })
    fillYou(container, 'password12', 'password99')
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByText('Passwords do not match.')).toBeInTheDocument()
    expect(api.setup).not.toHaveBeenCalled()
  })

  it('creates the install, shows the DSN, and can finish to Issues', async () => {
    const { container } = render(wrap(<SetupPage />))
    await screen.findByRole('heading', { name: 'You' })
    fillYou(container, 'password12', 'password12')
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    await screen.findByRole('heading', { name: 'Organisation' })
    fillField(container, 'Name', 'Acme')
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Continue' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Create install' }))
    await waitFor(() =>
      expect(api.setup).toHaveBeenCalledWith({
        name: 'Owner',
        password: 'password12',
        org_name: 'Acme',
        team_name: 'Engineering',
        project_name: 'App',
        project_key: 'APP',
      }),
    )
    expect(await screen.findByRole('heading', { name: 'Organisation DSN' })).toBeInTheDocument()
    expect(screen.getByText('http://pub:sec@127.0.0.1:8080/1')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Finish and go to Issues' }))
    await waitFor(() => expect(api.completeOnboarding).toHaveBeenCalled())
    expect(navigate).toHaveBeenCalledWith({ to: '/issues' })
  })

  it('rejects a short password and a long password', async () => {
    const { container } = render(wrap(<SetupPage />))
    await screen.findByRole('heading', { name: 'You' })
    fillYou(container, 'short', 'short')
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByText('Password must be at least 10 characters.')).toBeInTheDocument()
    fillYou(container, 'a'.repeat(73), 'a'.repeat(73))
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByText('Password must be at most 72 characters.')).toBeInTheDocument()
    expect(api.setup).not.toHaveBeenCalled()
  })

  it('rejects a project key the database would reject', async () => {
    const { container } = render(wrap(<SetupPage />))
    await screen.findByRole('heading', { name: 'You' })
    fillYou(container, 'password12', 'password12')
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    await screen.findByRole('heading', { name: 'Organisation' })
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Continue' }))
    fillField(container, 'Project key', 'APP-1')
    fireEvent.click(screen.getByRole('button', { name: 'Create install' }))
    expect(await screen.findByText('Key must be 2–6 characters, starting with A–Z, then A–Z or 0–9. Example: APP.')).toBeInTheDocument()
    expect(api.setup).not.toHaveBeenCalled()
  })

  it('omits the password from the saved draft', async () => {
    const { container } = render(wrap(<SetupPage />))
    await screen.findByRole('heading', { name: 'You' })
    fillYou(container, 'password12', 'password12')
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    await screen.findByRole('heading', { name: 'Organisation' })
    const raw = sessionStorage.getItem('bugdocket-setup-draft') ?? ''
    expect(raw).not.toContain('password12')
    expect(JSON.parse(raw).password).toBeUndefined()
  })

  it('shows a DSN load failure and a finish failure', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: true,
      onboarding_step: 'dsn',
      user: owner,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    vi.mocked(api.ingestKeys).mockRejectedValue(new Error('internal error'))
    vi.mocked(api.completeOnboarding).mockRejectedValue(new Error(''))
    render(wrap(<SetupPage />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Finish and go to Issues' }))
    expect(await screen.findByText('Could not finish setup. Try again.')).toBeInTheDocument()
  })

  it('skips optional panels through Later and Ready', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: true,
      onboarding_step: 'dsn',
      user: owner,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    vi.mocked(api.ingestKeys).mockResolvedValue([
      { id: 'k1', name: 'Default', dsn_id: 1, public_key: 'pub', reach: 'external', dsn: 'http://pub:sec@127.0.0.1:8080/1' },
    ])
    render(wrap(<SetupPage />))
    expect(await screen.findByRole('heading', { name: 'Organisation DSN' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByRole('heading', { name: 'More teams' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }))
    expect(await screen.findByRole('heading', { name: 'More projects' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }))
    expect(await screen.findByRole('heading', { name: 'Routing' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }))
    expect(await screen.findByRole('heading', { name: 'People' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }))
    expect(await screen.findByRole('heading', { name: 'Notifications' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }))
    expect(await screen.findByRole('heading', { name: 'Integrations' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }))
    expect(await screen.findByRole('heading', { name: 'Later in Settings' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByRole('heading', { name: 'Ready' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Go to Issues' }))
    await waitFor(() => expect(api.completeOnboarding).toHaveBeenCalled())
  })

  it('resumes from the saved onboarding step', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: true,
      onboarding_step: 'teams',
      user: owner,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    render(wrap(<SetupPage />))
    expect(await screen.findByRole('heading', { name: 'More teams' })).toBeInTheDocument()
  })

  it('says the organisation DSN is missing when the key list is empty', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: true,
      onboarding_step: 'dsn',
      user: owner,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    vi.mocked(api.ingestKeys).mockResolvedValue([])
    render(wrap(<SetupPage />))
    expect(await screen.findByText('The organisation DSN is missing. Copy it later from Settings → Ingest keys.')).toBeInTheDocument()
  })

  it('asks for a team before inviting a member', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: true,
      onboarding_step: 'people',
      user: owner,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    render(wrap(<SetupPage />))
    expect(await screen.findByRole('heading', { name: 'People' })).toBeInTheDocument()
    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'jane@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: 'Create invite' }))
    expect(await screen.findByText('Choose at least one team for this member.')).toBeInTheDocument()
    expect(api.createInvite).not.toHaveBeenCalled()
  })
})

function fillYou(container: HTMLElement, password: string, confirm: string) {
  fillField(container, 'Name', 'Owner')
  fillField(container, 'New password', password)
  fillField(container, 'Confirm password', confirm)
}

function fillField(container: HTMLElement, label: string, value: string) {
  const field = [...container.querySelectorAll('label')].find((el) => el.textContent === label)?.parentElement
  const input = field?.querySelector('input')
  if (!input) throw new Error(`missing field ${label}`)
  fireEvent.change(input, { target: { value } })
}
