import { useState, type ReactNode } from 'react'
import { cn } from '@/lib/utils'

export function JsonTree({
  value,
  openDepth = 1,
  className,
}: {
  value: unknown
  openDepth?: number
  className?: string
}) {
  return (
    <div className={cn('min-w-0 overflow-x-auto font-mono text-xs', className)}>
      <JsonNode value={value} depth={0} openDepth={openDepth} />
    </div>
  )
}

function JsonNode({
  name,
  value,
  depth,
  openDepth,
}: {
  name?: string
  value: unknown
  depth: number
  openDepth: number
}) {
  if (Array.isArray(value) || isRecord(value)) {
    return <JsonBranch name={name} value={value} depth={depth} openDepth={openDepth} />
  }
  return (
    <div className="break-all">
      {keyLabel(name)}
      {formatScalar(value)}
    </div>
  )
}

function JsonBranch({
  name,
  value,
  depth,
  openDepth,
}: {
  name?: string
  value: Record<string, unknown> | unknown[]
  depth: number
  openDepth: number
}) {
  const [open, setOpen] = useState(depth <= openDepth)
  const entries = Array.isArray(value) ? value.map((v, i) => [String(i), v] as const) : Object.entries(value)
  const [openBracket, closeBracket] = Array.isArray(value) ? ['[', ']'] : ['{', '}']

  if (entries.length === 0) {
    return (
      <div className="break-all">
        {keyLabel(name)}
        {openBracket}
        {closeBracket}
      </div>
    )
  }

  if (name == null) {
    return (
      <>
        {entries.map(([k, v]) => (
          <JsonNode key={k} name={k} value={v} depth={depth + 1} openDepth={openDepth} />
        ))}
      </>
    )
  }

  return (
    <details open={open}>
      <summary
        className="cursor-pointer break-all"
        onClick={(e) => {
          e.preventDefault()
          setOpen((next) => !next)
        }}
      >
        {keyLabel(name)}
        {open ? openBracket : `${openBracket}…${closeBracket}`}
      </summary>
      {open ? (
        <div className="ml-3 border-l border-border pl-3">
          {entries.map(([k, v]) => (
            <JsonNode key={k} name={k} value={v} depth={depth + 1} openDepth={openDepth} />
          ))}
          <div>{closeBracket}</div>
        </div>
      ) : null}
    </details>
  )
}

function keyLabel(name?: string): ReactNode {
  return name != null ? (
    <>
      <span className="text-muted-foreground">{name}:</span>{' '}
    </>
  ) : null
}

function isRecord(v: unknown): v is Record<string, unknown> {
  return v != null && typeof v === 'object' && !Array.isArray(v)
}

function formatScalar(v: unknown) {
  if (typeof v === 'string') return JSON.stringify(v)
  if (v === null) return 'null'
  if (typeof v === 'number' || typeof v === 'boolean') return String(v)
  return JSON.stringify(v)
}
