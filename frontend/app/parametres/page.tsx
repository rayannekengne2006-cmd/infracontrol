import type { Metadata } from 'next'
import { PageHeader } from '@/components/page-header'
import { SettingsOverview } from '@/components/settings/settings-overview'

export const metadata: Metadata = { title: 'Paramètres — Infracontrol' }

export default function SettingsPage() {
  return (
    <div className="mx-auto max-w-7xl">
      <PageHeader
        title="Paramètres"
        description="Préférences de supervision, notifications et sites suivis."
      />
      <SettingsOverview />
    </div>
  )
}
