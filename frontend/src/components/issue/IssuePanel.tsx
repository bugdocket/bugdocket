import { ChevronDown, type LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Card } from '@/components/ui/card'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Separator } from '@/components/ui/separator'
import { cn } from '@/lib/utils'

export function IssuePanel({
  title,
  icon: Icon,
  children,
  collapsible = false,
  defaultOpen = false,
  open,
  onOpenChange,
  className,
  corner = true,
}: {
  title: string
  icon: LucideIcon
  children: ReactNode
  collapsible?: boolean
  defaultOpen?: boolean
  open?: boolean
  onOpenChange?: (open: boolean) => void
  className?: string
  corner?: boolean
}) {
  const label = (
    <span className="flex min-w-0 items-center gap-2">
      <Icon className="size-4 shrink-0 text-muted-foreground" aria-hidden />
      {title}
    </span>
  )
  const titleBar = 'bg-muted/70'

  if (!collapsible) {
    return (
      <Card
        corner={corner}
        className={cn('flex h-full min-w-0 flex-col gap-0 overflow-hidden p-0 shadow-none', className)}
      >
        <div className={cn('px-4 py-3', titleBar)}>
          <h2 className="text-base font-semibold">{label}</h2>
        </div>
        <Separator />
        <div className="min-w-0 flex-1 px-4 py-3">{children}</div>
      </Card>
    )
  }

  return (
    <Collapsible
      open={open}
      defaultOpen={defaultOpen}
      onOpenChange={onOpenChange}
      className={cn('min-w-0', className)}
    >
      <Card corner={corner} className="flex min-w-0 flex-col gap-0 overflow-hidden p-0 shadow-none">
        <h2 className="text-base font-semibold">
          <CollapsibleTrigger
            className={cn(
              'group flex w-full items-center justify-between gap-3 px-4 py-3 text-left outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-primary/50',
              titleBar,
              corner && 'pr-8',
            )}
          >
            {label}
            <ChevronDown
              className="size-4 shrink-0 text-muted-foreground transition-transform group-data-[state=open]:rotate-180"
              aria-hidden
            />
          </CollapsibleTrigger>
        </h2>
        <CollapsibleContent>
          <Separator />
          <div className="px-4 py-3">{children}</div>
        </CollapsibleContent>
      </Card>
    </Collapsible>
  )
}
