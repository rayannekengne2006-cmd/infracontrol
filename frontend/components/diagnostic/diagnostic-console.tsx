import { BackendEmptyState } from '@/components/backend-empty-state'
import { Panel } from '@/components/page-header'

export function DiagnosticConsole() {
  return (
    <Panel title="Diagnostics réseau" description="Ping, traceroute, DNS et vérification de ports">
      <BackendEmptyState message="Les diagnostics seront disponibles une fois le backend connecté." />
    </Panel>
  )
}
