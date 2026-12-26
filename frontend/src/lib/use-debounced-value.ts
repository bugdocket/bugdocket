import { useEffect, useState } from 'react'

export function useDebouncedValue(value: string, ms: number) {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    if (value === debounced) return
    const timer = setTimeout(() => setDebounced(value), ms)
    return () => clearTimeout(timer)
  }, [value, debounced, ms])
  return debounced
}
