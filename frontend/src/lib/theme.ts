export type Theme = 'light' | 'dark' | 'system'

const KEY = 'bugdocket-theme'

export function getStoredTheme(): Theme {
  try {
    const v = localStorage.getItem(KEY)
    if (v === 'light' || v === 'dark' || v === 'system') return v
  } catch {
    /* ignore */
  }
  return 'system'
}

export function getTheme(): Theme {
  if (typeof document === 'undefined') return 'system'
  return getStoredTheme()
}

function systemDark() {
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

export function resolvedDark(theme: Theme = getStoredTheme()) {
  return theme === 'dark' || (theme === 'system' && systemDark())
}

export function applyTheme(theme: Theme = getStoredTheme()) {
  const dark = resolvedDark(theme)
  document.documentElement.classList.toggle('dark', dark)
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
}

export function setTheme(theme: Theme) {
  try {
    localStorage.setItem(KEY, theme)
  } catch {
    /* ignore */
  }
  applyTheme(theme)
}

export function initTheme() {
  applyTheme()
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
    if (getStoredTheme() === 'system') applyTheme('system')
  })
}
