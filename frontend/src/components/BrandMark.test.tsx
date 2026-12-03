import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BrandMark } from './BrandMark'

describe('BrandMark', () => {
  it('uses the white mark on the navy sidebar', () => {
    const { container } = render(<BrandMark />)
    const imgs = container.querySelectorAll('img')
    expect(imgs[0]).toHaveClass('hidden')
    expect(imgs[1]).toHaveAttribute('src', '/logo-dark.svg')
    expect(imgs[1]).not.toHaveClass('hidden')
  })

  it('uses the navy mark on a light page and the white mark in dark mode', () => {
    const { container } = render(<BrandMark tone="page" />)
    const imgs = container.querySelectorAll('img')
    expect(imgs[0]).toHaveAttribute('src', '/logo-light.svg')
    expect(imgs[0]).toHaveClass('dark:hidden')
    expect(imgs[1]).toHaveAttribute('src', '/logo-dark.svg')
    expect(imgs[1]).toHaveClass('hidden', 'dark:block')
  })
})
