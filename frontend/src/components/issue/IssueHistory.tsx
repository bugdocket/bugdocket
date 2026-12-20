import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { MarkdownEditor } from '@/components/MarkdownEditor'
import { HistoryList } from '@/components/issue/HistoryList'
import { Button } from '@/components/ui/button'
import { api, type HistoryEntry } from '@/lib/api'

export function IssueHistory({ issueId, history }: { issueId: string; history: HistoryEntry[] }) {
  const qc = useQueryClient()
  const [body, setBody] = useState('')
  const [composeKey, setComposeKey] = useState(0)

  function refresh() {
    return qc.invalidateQueries({ queryKey: ['issue', issueId, 'history'] })
  }

  const create = useMutation({
    mutationFn: () => api.createIssueComment(issueId, { body }),
    onSuccess: async () => {
      setBody('')
      setComposeKey((n) => n + 1)
      await refresh()
    },
  })
  const save = useMutation({
    mutationFn: ({ id, next }: { id: string; next: string }) => api.updateIssueComment(issueId, id, { body: next }),
    onSuccess: refresh,
  })
  const remove = useMutation({
    mutationFn: (id: string) => api.deleteIssueComment(issueId, id),
    onSuccess: refresh,
  })

  const error = create.error?.message ?? save.error?.message ?? remove.error?.message

  return (
    <div className="grid gap-6">
      <form
        className="grid gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (!body.trim() || create.isPending) return
          create.mutate()
        }}
      >
        <MarkdownEditor key={composeKey} value={body} onChange={setBody} label="Comment" />
        <div>
          <Button type="submit" disabled={create.isPending || !body.trim()}>
            Comment
          </Button>
        </div>
      </form>
      {error ? <p className="text-sm text-destructive">{error}</p> : null}
      <HistoryList
        history={history}
        saving={save.isPending}
        deleting={remove.isPending}
        onSave={async (id, next) => {
          await save.mutateAsync({ id, next })
        }}
        onDelete={async (id) => {
          await remove.mutateAsync(id)
        }}
      />
    </div>
  )
}
