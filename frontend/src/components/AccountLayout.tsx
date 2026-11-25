import { Outlet, useNavigate, useRouterState } from '@tanstack/react-router'
import { Shell } from '@/components/Shell'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'

const links = [
  { to: '/account', label: 'Profile' },
  { to: '/account/tokens', label: 'API tokens' },
] as const

export function AccountLayout() {
  const navigate = useNavigate()
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const current = pathname.startsWith('/account/tokens') ? '/account/tokens' : '/account'

  return (
    <Shell>
      <h1 className="text-xl font-semibold tracking-tight">Account</h1>
      <p className="mt-1 text-sm text-muted-foreground">Your profile and personal API tokens.</p>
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
