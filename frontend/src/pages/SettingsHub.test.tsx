import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { SettingsHub } from './SettingsHub'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

describe('SettingsHub', () => {
  it('groups settings into categorized cards', () => {
    const { container } = render(<SettingsHub />)
    expect(screen.getByRole('heading', { name: 'Settings' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Workspace' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Directory' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Ingest' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /^Organisation/ })).toHaveAttribute('href', '/settings/organisation')
    expect(screen.getByRole('link', { name: /^Notifications/ })).toHaveAttribute('href', '/settings/notifications')
    expect(screen.getByRole('link', { name: /^Integrations/ })).toHaveAttribute('href', '/settings/integrations')
    expect(screen.getByRole('link', { name: /^Teams/ })).toHaveAttribute('href', '/settings/teams')
    expect(screen.getByRole('link', { name: /^People/ })).toHaveAttribute('href', '/settings/people')
    expect(screen.getByRole('link', { name: /^Ingest keys/ })).toHaveAttribute('href', '/settings/ingest')
    expect(screen.getByRole('link', { name: /^Routing/ })).toHaveAttribute('href', '/settings/rules')
    expect(screen.getByRole('link', { name: /^Grouping/ })).toHaveAttribute('href', '/settings/grouping')
    expect(container.getElementsByClassName('corner-mark')).toHaveLength(8)
  })
})
