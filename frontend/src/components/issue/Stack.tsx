import { useState } from 'react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import type { DisplayException, DisplayFrame } from '@/lib/api'
import { cn } from '@/lib/utils'

export function Stack({ exceptions }: { exceptions: DisplayException[] }) {
  if (!exceptions.length) return null
  return (
    <div className="grid min-w-0 gap-6">
      {exceptions.map((ex, i) => (
        <ExceptionStack key={i} ex={ex} />
      ))}
    </div>
  )
}

function ExceptionStack({ ex }: { ex: DisplayException }) {
  const frames = [...(ex.frames ?? [])].reverse()
  const libraryCount = frames.filter((f) => f.in_app === false).length
  const canHideLibrary = libraryCount > 0 && libraryCount < frames.length
  const [showLibrary, setShowLibrary] = useState(!canHideLibrary)
  const visible = showLibrary ? frames : frames.filter((f) => f.in_app !== false)

  return (
    <div>
      <h2 className="font-mono text-sm font-semibold">
        {ex.type}
        {ex.value ? <span className="font-normal text-muted-foreground">: {ex.value}</span> : null}
      </h2>
      {ex.module ? <p className="mt-0.5 font-mono text-xs text-muted-foreground">{shortModule(ex.module)}</p> : null}
      <ol className="mt-3 grid gap-1">
        {visible.map((frame, j) => (
          <FrameRow key={j} frame={frame} crashing={frame === frames[0]} />
        ))}
      </ol>
      {canHideLibrary ? (
        <Button className="mt-2" type="button" size="sm" variant="ghost" onClick={() => setShowLibrary((v) => !v)}>
          {showLibrary ? 'Hide library frames' : `Show ${libraryCount} more frames`}
        </Button>
      ) : null}
    </div>
  )
}

function FrameRow({ frame, crashing }: { frame: DisplayFrame; crashing: boolean }) {
  const inApp = frame.in_app !== false
  const file = frame.filename || frame.abs_path
  const fileLabel = file ? basename(file) : null
  const loc = fileLabel && frame.lineno != null ? `${fileLabel}:${frame.lineno}` : fileLabel
  const module = shortModule(frame.module)
  return (
    <li
      className={cn(
        'min-w-0 rounded-md border px-3 py-2 font-mono text-xs',
        crashing ? 'border-primary/40 bg-muted' : 'border-transparent',
        inApp ? 'text-foreground' : 'text-muted-foreground',
      )}
    >
      <div className="flex flex-wrap items-baseline gap-2">
        <span className="font-medium">{frame.function || '<unknown>'}</span>
        {inApp ? <Badge>in-app</Badge> : null}
      </div>
      {loc ? (
        <div className="mt-0.5 break-all text-muted-foreground" title={file ?? undefined}>
          {loc}
        </div>
      ) : null}
      {module ? <div className="mt-0.5 break-all text-muted-foreground">{module}</div> : null}
      {frame.context_line ? (
        <pre className="mt-2 min-w-0 overflow-x-auto whitespace-pre-wrap break-all text-[11px] leading-5 text-foreground">
          {frame.pre_context?.map((l, i) => (
            <div key={`pre-${i}`} className="text-muted-foreground">
              {l}
            </div>
          ))}
          <div className="bg-accent/20">{frame.context_line}</div>
          {frame.post_context?.map((l, i) => (
            <div key={`post-${i}`} className="text-muted-foreground">
              {l}
            </div>
          ))}
        </pre>
      ) : null}
      {frame.vars && Object.keys(frame.vars).length > 0 ? (
        <pre className="mt-2 min-w-0 overflow-x-auto whitespace-pre-wrap break-all text-[11px] text-muted-foreground">
          {JSON.stringify(frame.vars, null, 2)}
        </pre>
      ) : null}
    </li>
  )
}

function shortModule(module?: string) {
  if (!module) return ''
  return module.split(',')[0]
}

function basename(path: string) {
  return path.split(/[\\/]/).pop() || path
}
