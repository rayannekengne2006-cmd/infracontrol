import type { Metadata } from 'next'
import { PageHeader } from '@/components/page-header'
import { SettingsForm } from '@/components/settings/settings-form'

export const metadata: Metadata = { title: 'Paramètres — Infracontrol' }

export default function SettingsPage() {
  return (
    <div className="mx-auto max-w-7xl">
      <PageHeader
        title="Paramètres"
        description="Configurez les préférences de supervision, les alertes et les sites suivis."
      />
      <SettingsForm />
    </div>
  )
}
