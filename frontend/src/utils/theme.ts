export function currentIsDark(): boolean {
  const explicit = document.documentElement.dataset.theme
  if (explicit === 'dark') return true
  if (explicit === 'light') return false
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

export function toggleTheme(): boolean {
  const nextDark = !currentIsDark()
  const value = nextDark ? 'dark' : 'light'
  document.documentElement.dataset.theme = value
  try {
    localStorage.setItem('mediahub:theme', value)
  } catch {
    /* ignore */
  }
  return nextDark
}
