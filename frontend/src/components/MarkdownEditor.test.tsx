import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MarkdownEditor } from './MarkdownEditor'

describe('MarkdownEditor', () => {
  it('shows the Linear prefill as text', () => {
    const md = '[APP-1](http://localhost/issues/APP-1)\n\n**Project:** App\n**Seen:** 2 times'
    render(<MarkdownEditor value={md} onChange={() => {}} />)
    const box = screen.getByRole('textbox', { name: 'Description' })
    expect(box).toHaveTextContent('APP-1')
    expect(box).toHaveTextContent('Project: App')
    expect(box).toHaveTextContent('Seen: 2 times')
    expect(box.querySelector('a')).toHaveAttribute('href', 'http://localhost/issues/APP-1')
    expect(box.querySelector('strong')).toHaveTextContent('Project:')
  })

  it('uses the given label', () => {
    render(<MarkdownEditor value="" onChange={() => {}} label="Comment" />)
    expect(screen.getByRole('textbox', { name: 'Comment' })).toBeInTheDocument()
  })
})
