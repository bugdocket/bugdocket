import { Badge } from '@/components/ui/badge'
import type { DisplayException, DisplayFrame } from '@/lib/api'
import { cn } from '@/lib/utils'

export function Stack({ exceptions }: { exceptions: DisplayException[] }) {
  if (!exceptions.length) return null
  return (
    <div className="grid min-w-0 gap-6">
      {exceptions.map((ex, i) => (
        <div key={i}>
          <h2 className="font-mono text-sm font-semibold">
            {ex.type}
            {ex.value ? <span className="font-normal text-muted-foreground">: {ex.value}</span> : null}
          </h2>
          {ex.module ? <p className="mt-0.5 font-mono text-xs text-muted-foreground">{ex.module}</p> : null}
          <ol className="mt-3 grid gap-1">
            {[...(ex.frames ?? [])].reverse().map((frame, j) => (
              <FrameRow key={j} frame={frame} crashing={j === 0} />
            ))}
          </ol>
        </div>
      ))}
    </div>
  )
}

function FrameRow({ frame, crashing }: { frame: DisplayFrame; crashing: boolean }) {
  const file = frame.filename || frame.abs_path || '?'
  const loc = frame.lineno != null ? `${file}:${frame.lineno}` : file
  const inApp = frame.in_app !== false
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
        <span className="text-muted-foreground">{loc}</span>
        {inApp ? <Badge>in-app</Badge> : null}
      </div>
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
