import { Info } from 'lucide-react'

export function BackendEmptyState({
  message = 'Les données backend ne sont pas encore branchées à cette page.',
}: {
  message?: string
}) {
  return (
    <div className="flex items-start justify-center gap-2 px-4 py-10 text-center text-sm text-muted-foreground">
      <Info className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <p>{message}</p>
    </div>
  )
}
