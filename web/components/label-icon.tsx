import { ShieldCheck, ShieldX, TriangleAlert } from "lucide-react"
import type { LabelIcon as IconName } from "@/lib/format"

const icons = {
  "shield-check": ShieldCheck,
  "triangle-alert": TriangleAlert,
  "shield-x": ShieldX,
} as const

// LabelIcon renders the icon for a verdict label.
export function LabelIcon({
  name,
  className,
}: {
  name: IconName
  className?: string
}) {
  const Icon = icons[name]
  return <Icon className={className} aria-hidden="true" focusable="false" />
}
