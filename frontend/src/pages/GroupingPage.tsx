import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ChevronDown, ChevronUp, Pencil, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { CardList, ListRow } from '@/components/CardList'
import { fingerprintConditionSummary } from '@/components/FingerprintConditionsEditor'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api, type GroupingFingerprintRule, type GroupingRewriteRule } from '@/lib/api'

export function GroupingPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const rewrite = useQuery({ queryKey: ['grouping-rewrite-rules'], queryFn: api.groupingRewriteRules })
  const fingerprint = useQuery({ queryKey: ['grouping-fingerprint-rules'], queryFn: api.groupingFingerprintRules })
  const [previewMessage, setPreviewMessage] = useState('')
  const preview = useMutation({
    mutationFn: () => api.previewGroupingRewrite(previewMessage),
  })
  const reorderRewrite = useMutation({
    mutationFn: (ids: string[]) => api.reorderGroupingRewriteRules(ids),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['grouping-rewrite-rules'] }),
  })
  const reorderFingerprint = useMutation({
    mutationFn: (ids: string[]) => api.reorderGroupingFingerprintRules(ids),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['grouping-fingerprint-rules'] }),
  })

  function moveRewrite(index: number, dir: -1 | 1) {
    if (!rewrite.data) return
    const next = [...rewrite.data]
    const j = index + dir
    if (j < 0 || j >= next.length) return
    const tmp = next[index]
    next[index] = next[j]
    next[j] = tmp
    reorderRewrite.mutate(next.map((r) => r.id))
  }

  function moveFingerprint(index: number, dir: -1 | 1) {
    if (!fingerprint.data) return
    const next = [...fingerprint.data]
    const j = index + dir
    if (j < 0 || j >= next.length) return
    const tmp = next[index]
    next[index] = next[j]
    next[j] = tmp
    reorderFingerprint.mutate(next.map((r) => r.id))
  }

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Grouping' }]} />
      <PageToolbar
        title="Grouping"
        description="Default grouping stays on. Rewrite rules change the grouping message after built-in normalisation. Fingerprint rules assign a group when they match. First matching fingerprint rule wins. SDK fingerprints still win. Changes apply to new events only."
        actions={
          <>
            <DropdownMenuItem onSelect={() => navigate({ to: '/settings/grouping/rewrite/new' })}>
              <Plus />
              Add rewrite rule
            </DropdownMenuItem>
            <DropdownMenuItem onSelect={() => navigate({ to: '/settings/grouping/fingerprint/new' })}>
              <Plus />
              Add fingerprint rule
            </DropdownMenuItem>
          </>
        }
      />
      <div className="grid gap-8">
        <section className="grid gap-3">
          <h2 className="text-sm font-medium text-muted-foreground">Rewrite rules</h2>
          <CardList
            rows={rewrite.data}
            loading={rewrite.isLoading}
            error={rewrite.error}
            empty="No rewrite rules."
            rowKey={(r) => r.id}
            render={(r) => {
              const i = rewrite.data?.findIndex((x) => x.id === r.id) ?? -1
              const total = rewrite.data?.length ?? 0
              return (
                <RewriteRow rule={r} index={i} total={total} onMove={moveRewrite} moving={reorderRewrite.isPending} />
              )
            }}
          />
        </section>
        <section className="grid gap-3">
          <h2 className="text-sm font-medium text-muted-foreground">Fingerprint rules</h2>
          <CardList
            rows={fingerprint.data}
            loading={fingerprint.isLoading}
            error={fingerprint.error}
            empty="No fingerprint rules."
            rowKey={(r) => r.id}
            render={(r) => {
              const i = fingerprint.data?.findIndex((x) => x.id === r.id) ?? -1
              const total = fingerprint.data?.length ?? 0
              return (
                <FingerprintRow
                  rule={r}
                  index={i}
                  total={total}
                  onMove={moveFingerprint}
                  moving={reorderFingerprint.isPending}
                />
              )
            }}
          />
        </section>
        <Card className="grid gap-3">
          <h2 className="text-sm font-medium">Preview</h2>
          <p className="text-sm text-muted-foreground">
            Paste a message to see the built-in form and the rewrite output used for grouping.
          </p>
          <Input
            aria-label="Preview message"
            value={previewMessage}
            onChange={(e) => setPreviewMessage(e.target.value)}
            placeholder="booking 3ae9c1d0 failed"
          />
          <Button type="button" className="w-fit" onClick={() => preview.mutate()} disabled={preview.isPending}>
            Preview
          </Button>
          {preview.error ? <p className="text-sm text-destructive">{preview.error.message}</p> : null}
          {preview.data ? (
            <div className="grid gap-2 text-sm">
              <p>
                <span className="text-muted-foreground">Normalised </span>
                <span className="font-mono">{preview.data.normalised_message || '—'}</span>
              </p>
              <p>
                <span className="text-muted-foreground">Rewrite </span>
                <span className="font-mono">{preview.data.rewrite_message || '—'}</span>
              </p>
            </div>
          ) : null}
        </Card>
      </div>
    </>
  )
}

function RewriteRow({
  rule,
  index,
  total,
  onMove,
  moving,
}: {
  rule: GroupingRewriteRule
  index: number
  total: number
  onMove: (index: number, dir: -1 | 1) => void
  moving: boolean
}) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const del = useMutation({
    mutationFn: () => api.deleteGroupingRewriteRule(rule.id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['grouping-rewrite-rules'] }),
  })

  function open() {
    navigate({ to: '/settings/grouping/rewrite/$id', params: { id: rule.id } })
  }

  return (
    <ListRow
      label={rule.name}
      onOpen={open}
      actions={
        <>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Move ${rule.name} up`}
            disabled={moving || index <= 0}
            onClick={() => onMove(index, -1)}
          >
            <ChevronUp className="size-3.5" />
            Up
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Move ${rule.name} down`}
            disabled={moving || index < 0 || index >= total - 1}
            onClick={() => onMove(index, 1)}
          >
            <ChevronDown className="size-3.5" />
            Down
          </Button>
          <ActionsMenu icon label={`${rule.name} actions`}>
            <DropdownMenuItem onSelect={open}>
              <Pencil />
              Edit
            </DropdownMenuItem>
            <DropdownMenuItem
              variant="destructive"
              disabled={del.isPending}
              onSelect={() => {
                if (confirm(`Delete ${rule.name}?`)) del.mutate()
              }}
            >
              <Trash2 />
              Delete
            </DropdownMenuItem>
          </ActionsMenu>
        </>
      }
    >
      <span className="w-7 shrink-0 text-center font-mono text-sm tabular-nums text-muted-foreground">{index + 1}</span>
      <span className="min-w-0 flex-1">
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="truncate text-sm font-medium">{rule.name}</span>
          {rule.enabled ? null : <Badge>disabled</Badge>}
        </span>
        <span className="block truncate font-mono text-xs text-muted-foreground">
          {rule.pattern} → {rule.replacement || '∅'}
        </span>
      </span>
    </ListRow>
  )
}

function FingerprintRow({
  rule,
  index,
  total,
  onMove,
  moving,
}: {
  rule: GroupingFingerprintRule
  index: number
  total: number
  onMove: (index: number, dir: -1 | 1) => void
  moving: boolean
}) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const del = useMutation({
    mutationFn: () => api.deleteGroupingFingerprintRule(rule.id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['grouping-fingerprint-rules'] }),
  })

  function open() {
    navigate({ to: '/settings/grouping/fingerprint/$id', params: { id: rule.id } })
  }

  return (
    <ListRow
      label={rule.name}
      onOpen={open}
      actions={
        <>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Move ${rule.name} up`}
            disabled={moving || index <= 0}
            onClick={() => onMove(index, -1)}
          >
            <ChevronUp className="size-3.5" />
            Up
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Move ${rule.name} down`}
            disabled={moving || index < 0 || index >= total - 1}
            onClick={() => onMove(index, 1)}
          >
            <ChevronDown className="size-3.5" />
            Down
          </Button>
          <ActionsMenu icon label={`${rule.name} actions`}>
            <DropdownMenuItem onSelect={open}>
              <Pencil />
              Edit
            </DropdownMenuItem>
            <DropdownMenuItem
              variant="destructive"
              disabled={del.isPending}
              onSelect={() => {
                if (confirm(`Delete ${rule.name}?`)) del.mutate()
              }}
            >
              <Trash2 />
              Delete
            </DropdownMenuItem>
          </ActionsMenu>
        </>
      }
    >
      <span className="w-7 shrink-0 text-center font-mono text-sm tabular-nums text-muted-foreground">{index + 1}</span>
      <span className="min-w-0 flex-1">
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="truncate text-sm font-medium">{rule.name}</span>
          {rule.enabled ? null : <Badge>disabled</Badge>}
        </span>
        <span className="block truncate text-xs text-muted-foreground">
          {fingerprintConditionSummary(rule.conditions?.all)} → {rule.fingerprint.join(' · ')}
        </span>
      </span>
    </ListRow>
  )
}
