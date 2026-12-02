import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { ProjectHub } from './ProjectHub'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to, params }: { children?: ReactNode; to?: string; params?: { key?: string } }) => (
    <a href={String(to ?? '#').replace('$key', params?.key ?? '')}>{children}</a>
  ),
}))

describe('ProjectHub', () => {
  it('links project settings, integrations, and notifications', () => {
    render(<ProjectHub projectKey="PRD" />)
    expect(screen.getByRole('link', { name: /^Project settings/ })).toHaveAttribute('href', '/projects/PRD/detail/settings')
    expect(screen.getByRole('link', { name: /^Integrations/ })).toHaveAttribute('href', '/projects/PRD/detail/integrations')
    expect(screen.getByRole('link', { name: /^Notifications/ })).toHaveAttribute('href', '/projects/PRD/detail/notifications')
  })
})
