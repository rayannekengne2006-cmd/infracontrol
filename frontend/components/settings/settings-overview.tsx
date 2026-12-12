import { BellRing, Building2, ShieldCheck } from 'lucide-react'
import { BackendEmptyState } from '@/components/backend-empty-state'
import { Panel } from '@/components/page-header'

export function SettingsOverview() {
  return (
    <div className="space-y-4">
      <div className="rounded-lg border bg-card">
        <BackendEmptyState message="Les paramètres seront affichés ici une fois le backend connecté." />
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <Panel title="Supervision">
          <div className="flex items-center gap-3 p-4 text-sm text-muted-foreground">
            <ShieldCheck className="size-4 shrink-0" aria-hidden="true" />
            Seuils et fréquence de collecte
          </div>
        </Panel>
        <Panel title="Notifications">
          <div className="flex items-center gap-3 p-4 text-sm text-muted-foreground">
            <BellRing className="size-4 shrink-0" aria-hidden="true" />
            Règles et canaux de notification
          </div>
        </Panel>
        <Panel title="Sites">
          <div className="flex items-center gap-3 p-4 text-sm text-muted-foreground">
            <Building2 className="size-4 shrink-0" aria-hidden="true" />
            Périmètre de supervision
          </div>
        </Panel>
      </div>
    </div>
  )
}
