import { useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

type Expand = 'default' | 'all' | 'none'

export function JsonTree({
  value,
  openDepth = 1,
  className,
}: {
  value: unknown
  openDepth?: number
  className?: string
}) {
  const [expand, setExpand] = useState<Expand>('default')
  const [gen, setGen] = useState(0)
  const [copied, setCopied] = useState(false)

  function setAll(next: Expand) {
    setExpand(next)
    setGen((n) => n + 1)
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(JSON.stringify(value, null, 2))
      setCopied(true)
    } catch {
      /* clipboard can be denied in some browsers */
    }
  }

  return (
    <div className={cn('grid min-w-0 gap-2', className)}>
      <div className="flex flex-wrap gap-1">
        <Button type="button" size="sm" variant="ghost" onClick={() => setAll('all')}>
          Expand all
        </Button>
        <Button type="button" size="sm" variant="ghost" onClick={() => setAll('none')}>
          Collapse all
        </Button>
        <Button type="button" size="sm" variant="ghost" onClick={() => void copy()}>
          {copied ? 'Copied' : 'Copy'}
        </Button>
      </div>
      <div key={gen} className="max-h-[480px] min-w-0 overflow-auto font-mono text-xs">
        <JsonNode value={value} depth={0} openDepth={openDepth} expand={expand} />
      </div>
    </div>
  )
}

function JsonNode({
  name,
  value,
  depth,
  openDepth,
  expand,
}: {
  name?: string
  value: unknown
  depth: number
  openDepth: number
  expand: Expand
}) {
  if (Array.isArray(value) || isRecord(value)) {
    return <JsonBranch name={name} value={value} depth={depth} openDepth={openDepth} expand={expand} />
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
  expand,
}: {
  name?: string
  value: Record<string, unknown> | unknown[]
  depth: number
  openDepth: number
  expand: Expand
}) {
  const [open, setOpen] = useState(() => initialOpen(depth, openDepth, expand))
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
          <JsonNode key={k} name={k} value={v} depth={depth + 1} openDepth={openDepth} expand={expand} />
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
          e.stopPropagation()
          setOpen((next) => !next)
        }}
      >
        {keyLabel(name)}
        {open ? openBracket : `${openBracket}…${closeBracket}`}
      </summary>
      {open ? (
        <div className="ml-3 border-l border-border pl-3">
          {entries.map(([k, v]) => (
            <JsonNode key={k} name={k} value={v} depth={depth + 1} openDepth={openDepth} expand={expand} />
          ))}
          <div>{closeBracket}</div>
        </div>
      ) : null}
    </details>
  )
}

function initialOpen(depth: number, openDepth: number, expand: Expand) {
  if (expand === 'all') return true
  if (expand === 'none') return false
  return depth <= openDepth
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
