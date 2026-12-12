import type { Metadata } from 'next'
import { PageHeader } from '@/components/page-header'
import { InventoryTable } from '@/components/inventory/inventory-table'

export const metadata: Metadata = { title: 'Inventaire des ordinateurs — Infracontrol' }

export default function InventoryPage() {
  return (
    <div className="mx-auto max-w-7xl">
      <PageHeader
        title="Inventaire des ordinateurs"
        description="Ordinateurs gérés, leur système d’exploitation, leurs ressources et leur état."
        actions={
          <>
            <Button variant="outline" size="sm">
              <Download aria-hidden="true" /> Exporter CSV
            </Button>
            <Button size="sm">
              <Plus aria-hidden="true" /> Ajouter
            </Button>
          </>
        }
      />
      <InventoryTable />
    </div>
  )
}
