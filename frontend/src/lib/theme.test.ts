import { afterEach, describe, expect, it } from 'vitest'
import { applyTheme, getStoredTheme, setTheme } from './theme'

afterEach(() => {
  localStorage.clear()
  document.documentElement.classList.remove('dark')
  document.documentElement.style.colorScheme = ''
})

describe('theme', () => {
  it('defaults to system', () => {
    expect(getStoredTheme()).toBe('system')
  })

  it('persists an explicit theme and applies it', () => {
    setTheme('light')
    expect(getStoredTheme()).toBe('light')
    expect(document.documentElement.classList.contains('dark')).toBe(false)

    setTheme('dark')
    expect(getStoredTheme()).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('applyTheme is a no-op on missing document class when light', () => {
    applyTheme('light')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })
})
