import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { AppSidebar } from '@/components/AppSidebar'
import { BrandMark } from '@/components/BrandMark'
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar'
import { TooltipProvider } from '@/components/ui/tooltip'
import { api } from '@/lib/api'

export function Shell({ children }: { children: ReactNode }) {
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })

  return (
    <TooltipProvider>
      <SidebarProvider className="min-h-svh">
        <AppSidebar
          role={boot.data?.user?.role}
          user={boot.data?.user ?? undefined}
          avatarRev={boot.dataUpdatedAt}
        />
        <SidebarInset className="min-w-0 overflow-auto">
          <div className="flex h-12 items-center gap-2 border-b border-border px-3 md:hidden">
            <SidebarTrigger />
            <BrandMark />
            <span className="font-semibold tracking-tight">bugdocket</span>
          </div>
          <div className="min-w-0 p-6">{children}</div>
        </SidebarInset>
      </SidebarProvider>
    </TooltipProvider>
  )
}
