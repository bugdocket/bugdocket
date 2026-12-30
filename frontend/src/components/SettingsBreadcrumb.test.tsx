import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { SettingsBreadcrumb } from './SettingsBreadcrumb'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

describe('SettingsBreadcrumb', () => {
  afterEach(cleanup)

  it('prefixes Settings and marks the last crumb as current', () => {
    render(
      <SettingsBreadcrumb crumbs={[{ label: 'Teams', to: '/settings/teams' }, { label: 'Platform' }]} />,
    )
    expect(screen.getByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    expect(screen.getByRole('link', { name: 'Teams' })).toHaveAttribute('href', '/settings/teams')
    expect(screen.getByText('Platform')).toHaveAttribute('aria-current', 'page')
  })

  it('renders an intermediate crumb without a destination as text, not a link', () => {
    render(<SettingsBreadcrumb crumbs={[{ label: 'People' }, { label: 'Invite created' }]} />)
    expect(screen.getByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    expect(screen.queryByRole('link', { name: 'People' })).toBeNull()
    expect(screen.getByText('People').tagName).toBe('SPAN')
    expect(screen.getByText('Invite created')).toHaveAttribute('aria-current', 'page')
  })

  it('can root the trail at Account', () => {
    render(<SettingsBreadcrumb crumbs={[{ label: 'Profile' }]} rootLabel="Account" rootTo="/account" />)
    expect(screen.getByRole('link', { name: 'Account' })).toHaveAttribute('href', '/account')
    expect(screen.getByText('Profile')).toHaveAttribute('aria-current', 'page')
  })
})
