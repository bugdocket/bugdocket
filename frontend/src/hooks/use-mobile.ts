import * as React from "react"

const MOBILE_BREAKPOINT = 768
const COMPACT_BREAKPOINT = 1024

function useMatchMaxWidth(maxPx: number) {
  const [matches, setMatches] = React.useState(() =>
    typeof window !== "undefined" ? window.innerWidth < maxPx : false,
  )

  React.useEffect(() => {
    const mql = window.matchMedia(`(max-width: ${maxPx - 1}px)`)
    const onChange = () => setMatches(window.innerWidth < maxPx)
    mql.addEventListener("change", onChange)
    onChange()
    return () => mql.removeEventListener("change", onChange)
  }, [maxPx])

  return matches
}

export function useIsMobile() {
  return useMatchMaxWidth(MOBILE_BREAKPOINT)
}

export function useIsCompact() {
  return useMatchMaxWidth(COMPACT_BREAKPOINT)
}
