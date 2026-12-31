import { useMutation, useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { BrandMark } from '@/components/BrandMark'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { passwordError } from '@/lib/errors'

export function InvitePage({ token }: { token: string }) {
  const navigate = useNavigate()
  const preview = useQuery({ queryKey: ['invite', token], queryFn: () => api.invitePreview(token) })
  const [password, setPassword] = useState('')
  const accept = useMutation({
    mutationFn: () => {
      const issue = passwordError(password)
      if (issue) return Promise.reject(new Error(issue))
      return api.acceptInvite(token, password)
    },
    onSuccess: () => navigate({ to: '/issues' }),
  })

  return (
    <div className="mx-auto flex min-h-screen max-w-md flex-col justify-center px-4">
      <div className="mb-2 flex items-center gap-1.5 text-primary dark:text-foreground">
        <BrandMark tone="page" />
        <h1 className="text-[22px] leading-7 font-semibold tracking-tight">bugdocket</h1>
      </div>
      {preview.isLoading ? <p className="text-sm text-muted-foreground">Loading invite…</p> : null}
      {preview.error ? <p className="text-sm text-destructive">{preview.error.message}</p> : null}
      {preview.data ? (
        <Card>
          <p className="mb-4 text-sm text-muted-foreground">
            Join {preview.data.org_name} as {preview.data.email} ({preview.data.role}).
          </p>
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              accept.mutate()
            }}
          >
            <div className="grid gap-1.5">
              <Label>Choose a password</Label>
              <Input type="password" required minLength={10} value={password} onChange={(e) => setPassword(e.target.value)} />
            </div>
            {accept.error ? <p className="text-sm text-destructive">{accept.error.message}</p> : null}
            <Button type="submit" disabled={accept.isPending}>
              {accept.isPending ? 'Joining…' : 'Accept invite'}
            </Button>
          </form>
        </Card>
      ) : null}
    </div>
  )
}
