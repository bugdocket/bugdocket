import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Project } from '@/lib/api'
import { TooltipProvider } from '@/components/ui/tooltip'
import { SidebarProvider } from '@/components/ui/sidebar'
import { AppSidebar } from './AppSidebar'

vi.mock('@tanstack/react-router', () => ({
  useRouterState: ({ select }: { select: (s: { location: { pathname: string } }) => unknown }) =>
    select({ location: { pathname: '/issues' } }),
  Link: ({
    children,
    to,
    params,
  }: {
    children?: ReactNode
    to?: string
    params?: { key?: string }
  }) => <a href={params?.key ? `/projects/${params.key}` : String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    projects: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function project(partial: Pick<Project, 'id' | 'key' | 'name' | 'open_count'>): Project {
  return {
    slug: partial.key.toLowerCase(),
    team_id: 't1',
    team_name: 'Platform',
    is_default: false,
    archived: false,
    slack_quiet_environments: [],
    ...partial,
  }
}

function renderSidebar(role?: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <TooltipProvider>
        <SidebarProvider>
          <AppSidebar role={role} />
        </SidebarProvider>
      </TooltipProvider>
    </QueryClientProvider>,
  )
}

describe('AppSidebar', () => {
  beforeEach(() => {
    Object.defineProperty(window, 'matchMedia', {
      writable: true,
      value: (query: string) => ({
        matches: false,
        media: query,
        addEventListener: () => {},
        removeEventListener: () => {},
        addListener: () => {},
        removeListener: () => {},
        dispatchEvent: () => false,
      }),
    })
    vi.mocked(api.projects).mockResolvedValue([
      project({ id: '1', key: 'PAY', name: 'Payments', open_count: 4 }),
      project({ id: '2', key: 'INV', name: 'Invoicing', open_count: 0 }),
    ])
  })

  it('shows the open issue count on each project', async () => {
    renderSidebar()
    expect(await screen.findByLabelText('4 open')).toBeInTheDocument()
    expect(screen.getByLabelText('0 open')).toBeInTheDocument()
    expect(screen.getByText('PAY')).toBeInTheDocument()
    expect(screen.getByText('INV')).toBeInTheDocument()
  })

  it('shows Events between Issues and Settings', async () => {
    renderSidebar('owner')
    const issues = (await screen.findAllByRole('link', { name: 'Issues' }))[0]
    const events = screen.getAllByRole('link', { name: 'Events' })[0]
    const settings = screen.getAllByRole('link', { name: 'Settings' })[0]
    expect(issues.compareDocumentPosition(events) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(events.compareDocumentPosition(settings) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(events).toHaveAttribute('href', '/events')
  })

  it('links to the dashboard', async () => {
    renderSidebar()
    const links = await screen.findAllByRole('link', { name: 'Dashboard' })
    expect(links.length).toBeGreaterThan(0)
    expect(links[0]).toHaveAttribute('href', '/dashboard')
  })

  it('sends the brand mark to the dashboard', async () => {
    renderSidebar()
    const brands = await screen.findAllByRole('link', { name: 'bugdocket' })
    expect(brands.length).toBeGreaterThan(0)
    for (const link of brands) {
      expect(link).toHaveAttribute('href', '/dashboard')
    }
  })
})
