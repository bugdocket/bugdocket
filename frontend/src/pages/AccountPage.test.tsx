import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AccountPage } from './AccountPage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    uploadAvatar: vi.fn(),
    deleteAvatar: vi.fn(),
    updateMe: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const user = {
  id: 'u1',
  organisation_id: 'o1',
  email: 'nick@example.com',
  name: 'Nick Melis',
  role: 'owner' as const,
  has_avatar: false,
  issue_preview: true,
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

function choosePicture(file: File) {
  const input = document.querySelector('input[type="file"]')
  if (!(input instanceof HTMLInputElement)) throw new Error('missing file input')
  fireEvent.change(input, { target: { files: [file] } })
}

describe('AccountPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      user,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    vi.mocked(api.uploadAvatar).mockReset()
    vi.mocked(api.deleteAvatar).mockReset()
    vi.mocked(api.updateMe).mockResolvedValue(user)
  })

  it('shows the picture limit and an upload error', async () => {
    vi.mocked(api.uploadAvatar).mockRejectedValue(new Error('picture is too large (2 MB max)'))
    render(wrap(<AccountPage />))
    expect(await screen.findByText('JPEG, PNG, GIF, or WebP. 2 MB max.')).toBeInTheDocument()
    choosePicture(new File(['too-big'], 'huge.png', { type: 'image/png' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('picture is too large (2 MB max)')
  })

  it('shows a fallback when the upload error has no message', async () => {
    vi.mocked(api.uploadAvatar).mockRejectedValue(new Error(''))
    render(wrap(<AccountPage />))
    await screen.findByRole('button', { name: 'Choose picture' })
    choosePicture(new File(['x'], 'a.png', { type: 'image/png' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Could not update picture')
  })

  it('shows a remove error', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      user: { ...user, has_avatar: true },
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    vi.mocked(api.deleteAvatar).mockRejectedValue(new Error('Could not remove picture'))
    render(wrap(<AccountPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Remove' }))
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Could not remove picture'))
  })

  it('stretches picture, profile, and password across the page', async () => {
    const { container } = render(wrap(<AccountPage />))
    expect(await screen.findByDisplayValue('Nick Melis')).toBeInTheDocument()
    expect(screen.getByRole('form', { name: 'Profile' })).toBeInTheDocument()
    expect(screen.getByRole('form', { name: 'Password' })).toBeInTheDocument()
    const cards = container.querySelectorAll('.rounded-lg.border.bg-card')
    expect(cards).toHaveLength(3)
    for (const card of cards) {
      expect(card.className).not.toMatch(/max-w-/)
    }
  })

  it('saves the profile name', async () => {
    render(wrap(<AccountPage />))
    fireEvent.change(await screen.findByDisplayValue('Nick Melis'), { target: { value: 'Nick' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateMe).toHaveBeenCalledWith({
        name: 'Nick',
        email: 'nick@example.com',
      }),
    )
    expect(await screen.findByText('Saved.')).toBeInTheDocument()
  })

  it('rejects a blank name', async () => {
    render(wrap(<AccountPage />))
    fireEvent.change(await screen.findByDisplayValue('Nick Melis'), { target: { value: '   ' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(await screen.findByText('Enter a name.')).toBeInTheDocument()
    expect(api.updateMe).not.toHaveBeenCalled()
  })

  it('rejects mismatched and long passwords', async () => {
    render(wrap(<AccountPage />))
    await screen.findByDisplayValue('Nick Melis')
    const form = screen.getByRole('form', { name: 'Password' })
    const inputs = form.querySelectorAll('input[type="password"]')
    fireEvent.change(inputs[0], { target: { value: 'password12' } })
    fireEvent.change(inputs[1], { target: { value: 'a'.repeat(73) } })
    fireEvent.change(inputs[2], { target: { value: 'a'.repeat(73) } })
    fireEvent.click(screen.getByRole('button', { name: 'Update password' }))
    expect(await screen.findByText('Password must be at most 72 characters.')).toBeInTheDocument()
    fireEvent.change(inputs[1], { target: { value: 'password99' } })
    fireEvent.change(inputs[2], { target: { value: 'password98' } })
    fireEvent.click(screen.getByRole('button', { name: 'Update password' }))
    expect(await screen.findByText('Passwords do not match.')).toBeInTheDocument()
    expect(api.updateMe).not.toHaveBeenCalled()
  })
})
