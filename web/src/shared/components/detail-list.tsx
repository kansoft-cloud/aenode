import type * as React from "react"
import { cn } from "@/lib/utils"

const AUTO_STACK_LENGTH = 28

interface DetailListProps {
  children: React.ReactNode
  className?: string
}

export function DetailList({ children, className }: DetailListProps) {
  return (
    <dl
      className={cn(
        "grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-6 gap-y-2 rounded-lg border bg-muted/30 px-3.5 py-2.5 text-sm",
        className
      )}
    >
      {children}
    </dl>
  )
}

interface DetailRowProps {
  label: React.ReactNode
  value: React.ReactNode
  stacked?: boolean
  valueClassName?: string
}

export function DetailRow({ label, value, stacked, valueClassName }: DetailRowProps) {
  const isStacked =
    stacked ??
    (typeof value === "string" &&
      (value.includes("\n") || value.trim().length > AUTO_STACK_LENGTH))

  const labelEl = <dt className="text-sm text-muted-foreground">{label}</dt>
  const valueEl = (
    <dd className={cn("min-w-0 text-sm wrap-anywhere", valueClassName)}>{value}</dd>
  )

  if (isStacked) {
    return (
      <div className="col-span-2 flex min-w-0 flex-col gap-0.5 sm:contents">
        {labelEl}
        {valueEl}
      </div>
    )
  }

  return (
    <>
      {labelEl}
      {valueEl}
    </>
  )
}
