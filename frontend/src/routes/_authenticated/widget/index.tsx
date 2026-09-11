import { createFileRoute } from '@tanstack/react-router'
import { WidgetExperience } from '@/features/widget'

export const Route = createFileRoute('/_authenticated/widget/')({
  component: WidgetExperience,
})
