import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Ban, CircleCheck, Pencil, UserPlus } from 'lucide-react'
import { useState } from 'react'
import { CardList, ListRow } from '@/components/CardList'
import { Field, SelectBox } from '@/components/Field'
import { MultiSelect } from '@/components/MultiSelect'
import { ActionsMenu, PageToolbar } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { UserAvatar } from '@/components/UserAvatar'
import { api, type Invite, type User, type UserAdmin } from '@/lib/api'

export function PeoplePage() {
  const users = useQuery({ queryKey: ['users'], queryFn: api.users })
  const invites = useQuery({ queryKey: ['invites'], queryFn: api.invites })
  const [inviteOpen, setInviteOpen] = useState(false)

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'People' }]} />
      <PageToolbar
        title="People"
        description="Invite members, assign teams, and set roles."
        actions={
          <DropdownMenuItem onSelect={() => setInviteOpen(true)}>
            <UserPlus />
            Invite person
          </DropdownMenuItem>
        }
      />
      <CardList
        rows={users.data}
        loading={users.isLoading}
        empty="No people yet."
        rowKey={(u) => u.id}
        render={(u) => <PersonRow user={u} />}
      />
      {invites.data && invites.data.length > 0 ? (
        <div className="mt-8">
          <h2 className="mb-3 text-sm font-medium">Pending invites</h2>
          <CardList
            rows={invites.data}
            empty="No pending invites."
            rowKey={(inv) => inv.id}
            render={(inv) => <InviteRow invite={inv} />}
          />
        </div>
      ) : null}
      <InviteDialog open={inviteOpen} onOpenChange={setInviteOpen} />
    </>
  )
}

function PersonRow({ user }: { user: UserAdmin }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const disable = useMutation({
    mutationFn: () => api.updateUser(user.id, { disabled: !user.disabled }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['users'] }),
  })

  function open() {
    navigate({ to: '/settings/people/$id', params: { id: user.id } })
  }

  return (
    <ListRow
      label={user.email}
      onOpen={open}
      actions={
        <ActionsMenu icon label={`${user.email} actions`}>
          <DropdownMenuItem onSelect={open}>
            <Pencil />
            Edit
          </DropdownMenuItem>
          <DropdownMenuItem disabled={disable.isPending} onSelect={() => disable.mutate()}>
            {user.disabled ? <CircleCheck /> : <Ban />}
            {user.disabled ? 'Enable' : 'Disable'}
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <UserAvatar
        name={user.name}
        email={user.email}
        hasAvatar={user.has_avatar}
        src={`/api/users/${user.id}/avatar`}
        tone="page"
        className="size-7 text-[10px]"
      />
      <span className="min-w-0 flex-1">
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="truncate text-sm font-medium">{user.name.trim() || user.email}</span>
          {user.disabled ? <Badge>disabled</Badge> : null}
        </span>
        <span className="block truncate text-xs text-muted-foreground">
          {[user.name.trim() ? user.email : null, user.role, user.team_names.join(', ') || null]
            .filter(Boolean)
            .join(' · ')}
        </span>
      </span>
    </ListRow>
  )
}

function InviteRow({ invite }: { invite: Invite }) {
  const qc = useQueryClient()
  const revoke = useMutation({
    mutationFn: () => api.revokeInvite(invite.id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['invites'] }),
  })

  return (
    <ListRow
      label={invite.email}
      actions={
        <ActionsMenu icon label={`${invite.email} invite actions`}>
          <DropdownMenuItem disabled={revoke.isPending} onSelect={() => revoke.mutate()}>
            <Ban />
            Revoke
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">{invite.email}</span>
        <span className="block truncate text-xs text-muted-foreground">
          {invite.role} · expires {new Date(invite.expires_at).toLocaleDateString()}
        </span>
      </span>
    </ListRow>
  )
}

function InviteDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const qc = useQueryClient()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams, enabled: open })
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<User['role']>('member')
  const [teamIDs, setTeamIDs] = useState<string[]>([])
  const [inviteURL, setInviteURL] = useState<string | null>(null)
  const create = useMutation({
    mutationFn: () => api.createInvite({ email, role, team_ids: teamIDs }),
    onSuccess: (inv) => {
      setEmail('')
      setTeamIDs([])
      setInviteURL(`${window.location.origin}/invite/${inv.token}`)
      qc.invalidateQueries({ queryKey: ['invites'] })
    },
  })

  function close(next: boolean) {
    if (!next) {
      setInviteURL(null)
      create.reset()
    }
    onOpenChange(next)
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent>
        {inviteURL ? (
          <div className="grid gap-3">
            <DialogHeader>
              <DialogTitle>Invite created</DialogTitle>
            </DialogHeader>
            <p className="text-xs text-muted-foreground">Copy this now. We only show the token once.</p>
            <code className="break-all rounded-md bg-muted px-2 py-1 font-mono text-xs">{inviteURL}</code>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => navigator.clipboard.writeText(inviteURL)}>
                Copy link
              </Button>
              <Button type="button" onClick={() => close(false)}>
                Done
              </Button>
            </DialogFooter>
          </div>
        ) : (
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              create.mutate()
            }}
          >
            <DialogHeader>
              <DialogTitle>Invite person</DialogTitle>
            </DialogHeader>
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
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => close(false)}>
                Cancel
              </Button>
              <Button type="submit" disabled={create.isPending}>
                Create invite link
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
