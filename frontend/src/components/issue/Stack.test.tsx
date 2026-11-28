import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { Stack } from './Stack'
import type { DisplayException, DisplayFrame } from '@/lib/api'

function frame(partial: Partial<DisplayFrame>): DisplayFrame {
  return { filename: '', ...partial }
}

const csharp: DisplayException = {
  type: 'System.NullReferenceException',
  value: 'Object reference not set to an instance of an object.',
  module: 'System.Private.CoreLib, Version=4.0.0.0, Culture=neutral, PublicKeyToken=7cec85d7bea7798e',
  frames: [
    frame({
      function: 'Throw',
      module: 'System.Runtime.ExceptionServices.ExceptionDispatchInfo',
      in_app: false,
    }),
    frame({
      function: 'Execute',
      module: 'Microsoft.AspNetCore.Mvc.RazorPages.Infrastructure.ExecutorFactory+VoidHandlerMethod',
      in_app: false,
    }),
    frame({
      function: 'OnGet',
      filename: '/home/david/Projects/app/Pages/Index.cshtml.cs',
      module: 'myWebApp.Pages.IndexModel',
      lineno: 22,
      in_app: true,
    }),
  ],
}

describe('Stack', () => {
  afterEach(cleanup)

  it('shows the in-app frame and hides library frames by default', () => {
    render(<Stack exceptions={[csharp]} />)
    expect(screen.getByText('OnGet')).toBeInTheDocument()
    expect(screen.getByText('Index.cshtml.cs:22')).toBeInTheDocument()
    expect(screen.getByText('myWebApp.Pages.IndexModel')).toBeInTheDocument()
    expect(screen.queryByText('Execute')).not.toBeInTheDocument()
    expect(screen.queryByText('?')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Show 2 more frames' })).toBeInTheDocument()
  })

  it('shows the module instead of a question mark for frames with no file', () => {
    render(<Stack exceptions={[csharp]} />)
    fireEvent.click(screen.getByRole('button', { name: 'Show 2 more frames' }))
    expect(screen.getByText('Execute')).toBeInTheDocument()
    expect(
      screen.getByText('Microsoft.AspNetCore.Mvc.RazorPages.Infrastructure.ExecutorFactory+VoidHandlerMethod'),
    ).toBeInTheDocument()
    expect(screen.queryByText('?')).not.toBeInTheDocument()
  })

  it('shows every frame when the next exception is only library frames', () => {
    const { rerender } = render(<Stack exceptions={[csharp]} />)
    expect(screen.queryByText('Throw')).not.toBeInTheDocument()
    rerender(
      <Stack
        exceptions={[
          {
            type: 'System.Exception',
            frames: [
              frame({ function: 'Throw', module: 'System.Runtime', in_app: false }),
              frame({ function: 'Execute', module: 'Microsoft.AspNetCore', in_app: false }),
            ],
          },
        ]}
      />,
    )
    expect(screen.getByText('Throw')).toBeInTheDocument()
    expect(screen.getByText('Execute')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /more frames/ })).not.toBeInTheDocument()
  })

  it('shortens the exception assembly name', () => {
    render(<Stack exceptions={[csharp]} />)
    expect(screen.getByText('System.Private.CoreLib')).toBeInTheDocument()
    expect(screen.queryByText(/PublicKeyToken/)).not.toBeInTheDocument()
  })
})
