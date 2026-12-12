import type { Metadata } from 'next'
import { PageHeader } from '@/components/page-header'
import { InventoryTable } from '@/components/inventory/inventory-table'

export const metadata: Metadata = { title: 'Inventaire des machines — Infracontrol' }

export default function InventoryPage() {
  return (
    <div className="mx-auto max-w-7xl">
      <PageHeader
        title="Inventaire des machines"
        description="Machines enregistrées dans Infracontrol, y compris celles enrôlées automatiquement par un agent."
      />
      <InventoryTable />
    </div>
  )
}
