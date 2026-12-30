import { Link } from '@tanstack/react-router'
import { KeyRound, Palette, UserRound, type LucideIcon } from 'lucide-react'
import { Card } from '@/components/ui/card'

const items = [
  {
    to: '/account/profile',
    title: 'Profile',
    subtitle: 'Name, email, password, and picture.',
    icon: UserRound,
  },
  {
    to: '/account/appearance',
    title: 'Appearance',
    subtitle: 'Issue list preview.',
    icon: Palette,
  },
  {
    to: '/account/tokens',
    title: 'API tokens',
    subtitle: 'Personal tokens for scripts and the HTTP API.',
    icon: KeyRound,
  },
] as const satisfies readonly { to: string; title: string; subtitle: string; icon: LucideIcon }[]

export function AccountHub() {
  return (
    <div>
      <h1 className="text-xl font-semibold tracking-tight">Account</h1>
      <p className="mt-1 text-sm text-muted-foreground">Your profile, appearance, and API tokens.</p>
      <div className="mt-8 grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {items.map((item) => (
          <Link key={item.to} to={item.to} className="block rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring">
            <Card className="h-full p-4 transition-colors hover:bg-muted/40">
              <div className="flex items-start gap-3">
                <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted">
                  <item.icon className="size-4" aria-hidden />
                </div>
                <div className="min-w-0">
                  <p className="font-medium">{item.title}</p>
                  <p className="mt-0.5 text-sm text-muted-foreground">{item.subtitle}</p>
                </div>
              </div>
            </Card>
          </Link>
        ))}
      </div>
    </div>
  )
}
