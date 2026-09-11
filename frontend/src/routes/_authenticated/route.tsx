import { createFileRoute } from '@tanstack/react-router'
import { AuthGate } from '@/components/auth-gate'
import { AuthenticatedLayout } from '@/components/layout/authenticated-layout'

export const Route = createFileRoute('/_authenticated')({
  component: () => (
    <AuthGate>
      <AuthenticatedLayout />
    </AuthGate>
  ),
})
