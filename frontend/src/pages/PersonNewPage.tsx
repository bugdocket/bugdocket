import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { MultiSelect } from '@/components/MultiSelect'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api, type User } from '@/lib/api'

export function PersonNewPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<User['role']>('member')
  const [teamIDs, setTeamIDs] = useState<string[]>([])
  const [inviteURL, setInviteURL] = useState<string | null>(null)
  const create = useMutation({
    mutationFn: () => {
      if (role === 'member' && teamIDs.length === 0) {
        return Promise.reject(new Error('Choose at least one team for this member.'))
      }
      return api.createInvite({ email, role, team_ids: teamIDs })
    },
    onSuccess: (inv) => {
      setInviteURL(`${window.location.origin}/invite/${inv.token}`)
      qc.invalidateQueries({ queryKey: ['invites'] })
    },
  })

  return (
    <div>
      <SettingsBreadcrumb
        crumbs={
          inviteURL
            ? [{ label: 'People' }, { label: 'Invite created' }]
            : [{ label: 'People', to: '/settings/people' }, { label: 'New' }]
        }
      />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">{inviteURL ? 'Invite created' : 'New'}</h1>
      <Card>
        {inviteURL ? (
          <div className="grid gap-3">
            <p className="text-sm text-muted-foreground">Copy this now. We only show the token once.</p>
            <code className="break-all rounded-md bg-muted px-2 py-1 font-mono text-xs">{inviteURL}</code>
            <div className="flex gap-2">
              <Button type="button" variant="outline" onClick={() => navigator.clipboard.writeText(inviteURL)}>
                Copy link
              </Button>
              <Button type="button" onClick={() => navigate({ to: '/settings/people' })}>
                Done
              </Button>
            </div>
          </div>
        ) : (
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              create.mutate()
            }}
          >
            <Field label="Email">
              <Input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
            </Field>
            <Field label="Role">
              <SelectBox
                value={role}
                onValueChange={(v) => setRole(v as User['role'])}
                options={[
                  { value: 'member', label: 'Member' },
                  { value: 'owner', label: 'Owner' },
                ]}
              />
            </Field>
            <Field label="Teams">
              <MultiSelect
                placeholder="Select"
                options={(teams.data ?? []).map((t) => ({ value: t.id, label: t.name }))}
                value={teamIDs}
                onChange={setTeamIDs}
              />
            </Field>
            {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
            <div className="flex gap-2">
              <Button type="button" variant="outline" onClick={() => navigate({ to: '/settings/people' })}>
                Cancel
              </Button>
              <Button type="submit" disabled={create.isPending}>
                Create invite link
              </Button>
            </div>
          </form>
        )}
      </Card>
    </div>
  )
}
