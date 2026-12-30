import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { AccountBreadcrumb } from '@/components/AccountBreadcrumb'
import { Card } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { api } from '@/lib/api'

export function AppearancePage() {
  const qc = useQueryClient()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const [draft, setDraft] = useState<boolean | null>(null)
  const preview = draft ?? boot.data?.user?.issue_preview ?? true
  const ready = !!boot.data?.user

  const save = useMutation({
    mutationFn: (issuePreview: boolean) => api.updateMe({ issue_preview: issuePreview }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['bootstrap'] }),
    onError: () => setDraft(null),
  })

  return (
    <>
      <AccountBreadcrumb crumbs={[{ label: 'Appearance' }]} />
      <div className="mb-4">
        <h1 className="text-xl font-semibold tracking-tight">Appearance</h1>
        <p className="mt-1 text-sm text-muted-foreground">How the issue list opens an issue.</p>
      </div>
      <Card className="grid max-w-xl gap-3">
        <label className="flex items-start gap-3 text-sm">
          <Checkbox
            className="mt-0.5"
            checked={preview}
            disabled={!ready || save.isPending}
            onCheckedChange={(value) => {
              const next = value === true
              setDraft(next)
              save.mutate(next)
            }}
            aria-label="Show issue preview"
          />
          <span>
            <span className="font-medium">Show issue preview</span>
            <span className="mt-0.5 block text-muted-foreground">
              When on, clicking a row opens the side preview. When off, a row opens the issue.
            </span>
          </span>
        </label>
        {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
        {save.isSuccess ? <p className="text-sm text-muted-foreground">Saved.</p> : null}
      </Card>
    </>
  )
}
