import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { SettingsBreadcrumb } from './SettingsBreadcrumb'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

describe('SettingsBreadcrumb', () => {
  it('prefixes Settings and marks the last crumb as current', () => {
    render(
      <SettingsBreadcrumb crumbs={[{ label: 'Teams', to: '/settings/teams' }, { label: 'Platform' }]} />,
    )
    expect(screen.getByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    expect(screen.getByRole('link', { name: 'Teams' })).toHaveAttribute('href', '/settings/teams')
    expect(screen.getByText('Platform')).toHaveAttribute('aria-current', 'page')
  })
})
