'use client'

import { usePathname } from 'next/navigation'
import type { ReactNode } from 'react'
import { AppHeader } from '@/components/app-header'
import { AppSidebar } from '@/components/app-sidebar'

export function AppShell({ children }: { children: ReactNode }) {
  const pathname = usePathname()

  if (pathname === '/connexion') {
    return <>{children}</>
  }

  return (
    <div className="flex min-h-dvh">
      <AppSidebar />
      <div className="flex min-w-0 flex-1 flex-col">
        <AppHeader />
        <main className="flex-1 px-4 py-6 md:px-8">{children}</main>
      </div>
    </div>
  )
}
