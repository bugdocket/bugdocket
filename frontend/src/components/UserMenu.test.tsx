import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SidebarProvider } from '@/components/ui/sidebar'
import { UserMenu } from './UserMenu'

vi.mock('@/lib/api', () => ({
  api: { logout: vi.fn() },
}))

import { api } from '@/lib/api'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
  useNavigate: () => () => {},
}))

function renderMenu() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <SidebarProvider>
        <UserMenu email="ada@example.com" name="Ada Chen" version="v0.2.0" />
      </SidebarProvider>
    </QueryClientProvider>,
  )
}

describe('UserMenu', () => {
  afterEach(cleanup)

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
  })

  it('opens About with the release version', async () => {
    const user = userEvent.setup()
    renderMenu()
    await user.click(screen.getByRole('button', { name: 'Ada Chen' }))
    await user.click(await screen.findByRole('menuitem', { name: 'About' }))
    expect(await screen.findByRole('dialog', { name: 'bugdocket' })).toBeInTheDocument()
    expect(screen.getByText('v0.2.0')).toBeInTheDocument()
  })

  it('shows a logout failure and stays signed in', async () => {
    vi.mocked(api.logout).mockRejectedValue(new Error(''))
    const user = userEvent.setup()
    renderMenu()
    await user.click(screen.getByRole('button', { name: 'Ada Chen' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Sign out' }))
    expect(await screen.findByText('Could not sign out. Try again.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Ada Chen' })).toBeInTheDocument()
  })
})
