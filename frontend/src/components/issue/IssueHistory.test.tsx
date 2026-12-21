import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { HistoryEntry } from '@/lib/api'
import { IssueHistory } from './IssueHistory'

vi.mock('@/components/MarkdownEditor', () => ({
  MarkdownEditor: ({
    value,
    onChange,
    label = 'Description',
  }: {
    value: string
    onChange: (markdown: string) => void
    label?: string
  }) => <textarea aria-label={label} value={value} onChange={(e) => onChange(e.target.value)} />,
}))

vi.mock('@/components/MarkdownView', () => ({
  MarkdownView: ({ value }: { value: string }) => <div>{value}</div>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    createIssueComment: vi.fn(),
    updateIssueComment: vi.fn(),
    deleteIssueComment: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const comment: HistoryEntry = {
  id: '4',
  kind: 'commented',
  actor_email: 'ada@example.com',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
  body: '**retry** the worker',
  can_edit: true,
  can_delete: true,
}

const resolved: HistoryEntry = {
  id: '3',
  kind: 'resolved',
  actor_email: 'ada@example.com',
  created_at: '2026-01-02T00:00:00Z',
}

function renderHistory(history: HistoryEntry[]) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <IssueHistory issueId="OPS-9" history={history} />
    </QueryClientProvider>,
  )
}

describe('IssueHistory', () => {
  afterEach(() => {
    cleanup()
    vi.mocked(api.createIssueComment).mockReset()
    vi.mocked(api.updateIssueComment).mockReset()
    vi.mocked(api.deleteIssueComment).mockReset()
  })

  it('posts a new comment from the compose box', async () => {
    vi.mocked(api.createIssueComment).mockResolvedValue(comment)
    renderHistory([resolved])
    fireEvent.change(screen.getByRole('textbox', { name: 'Comment' }), { target: { value: 'looked at the stack' } })
    fireEvent.click(screen.getByRole('button', { name: 'Comment' }))
    await waitFor(() => expect(api.createIssueComment).toHaveBeenCalledWith('OPS-9', { body: 'looked at the stack' }))
  })

  it('lets the author edit and delete their comment', async () => {
    vi.mocked(api.updateIssueComment).mockResolvedValue({ ...comment, body: 'fixed' })
    vi.mocked(api.deleteIssueComment).mockResolvedValue(undefined)
    renderHistory([comment, resolved])
    expect(screen.getByText('**retry** the worker')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Edit' }))
    fireEvent.change(screen.getByRole('textbox', { name: 'Edit comment' }), { target: { value: 'fixed' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(api.updateIssueComment).toHaveBeenCalledWith('OPS-9', '4', { body: 'fixed' }))

    fireEvent.click(await screen.findByRole('button', { name: 'Delete' }))
    expect(await screen.findByText('Delete this comment?')).toBeInTheDocument()
    const deletes = screen.getAllByRole('button', { name: 'Delete' })
    fireEvent.click(deletes[deletes.length - 1])
    await waitFor(() => expect(api.deleteIssueComment).toHaveBeenCalledWith('OPS-9', '4'))
  })

  it('hides edit and delete when the caller cannot change the comment', () => {
    renderHistory([{ ...comment, can_edit: false, can_delete: false }, resolved])
    expect(screen.getByText('**retry** the worker')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Edit' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Delete' })).not.toBeInTheDocument()
  })

  it('does not post a blank comment', () => {
    renderHistory([resolved])
    expect(screen.getByRole('button', { name: 'Comment' })).toBeDisabled()
    fireEvent.change(screen.getByRole('textbox', { name: 'Comment' }), { target: { value: '   ' } })
    expect(screen.getByRole('button', { name: 'Comment' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: 'Comment' }))
    expect(api.createIssueComment).not.toHaveBeenCalled()
  })

  it('shows the API error when a comment cannot be saved', async () => {
    vi.mocked(api.createIssueComment).mockRejectedValue(new Error('comment required'))
    renderHistory([resolved])
    fireEvent.change(screen.getByRole('textbox', { name: 'Comment' }), { target: { value: 'looked at the stack' } })
    fireEvent.click(screen.getByRole('button', { name: 'Comment' }))
    expect(await screen.findByText('comment required')).toBeInTheDocument()
  })
})
