import { useQuery } from '@tanstack/react-query'
import { Outlet, useNavigate, useRouterState } from '@tanstack/react-router'
import { Shell } from '@/components/Shell'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { api } from '@/lib/api'

const links = [
  { to: '/settings', label: 'Organisation' },
  { to: '/settings/notifications', label: 'Notifications' },
  { to: '/settings/teams', label: 'Teams' },
  { to: '/settings/people', label: 'People' },
  { to: '/settings/ingest', label: 'Ingest keys' },
  { to: '/settings/rules', label: 'Routing' },
] as const

export function SettingsLayout() {
  const navigate = useNavigate()
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const role = boot.data?.user?.role
  const current = links.find((l) => (l.to === '/settings' ? pathname === '/settings' : pathname.startsWith(l.to)))?.to ?? '/settings'

  if (boot.isLoading) {
    return (
      <Shell>
        <p className="text-sm text-muted-foreground">Loading…</p>
      </Shell>
    )
  }
  if (role !== 'owner') {
    return (
      <Shell>
        <h1 className="text-xl font-semibold tracking-tight">Settings</h1>
        <p className="mt-2 text-sm text-muted-foreground">Only owners can change organisation settings.</p>
      </Shell>
    )
  }

  return (
    <Shell>
      <h1 className="text-xl font-semibold tracking-tight">Settings</h1>
      <Tabs
        value={current}
        onValueChange={(v) => navigate({ to: v as (typeof links)[number]['to'] })}
        className="mt-4 gap-0"
      >
        <TabsList variant="line" className="mb-6 h-auto w-full justify-start rounded-none border-b border-border bg-transparent p-0">
          {links.map((l) => (
            <TabsTrigger key={l.to} value={l.to} className="rounded-none">
              {l.label}
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>
      <Outlet />
    </Shell>
  )
}
