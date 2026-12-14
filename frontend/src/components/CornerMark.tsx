export function CornerMark() {
  return (
    <span
      aria-hidden
      className="corner-mark pointer-events-none absolute inset-0 z-10 overflow-hidden rounded-[inherit]"
    >
      <span className="absolute top-0 right-0 border-t-[22px] border-l-[22px] border-t-accent border-l-transparent" />
    </span>
  )
}
