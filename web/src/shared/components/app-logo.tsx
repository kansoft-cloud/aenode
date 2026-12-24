import { cn } from "@/lib/utils"
import { withBasePath } from "@/shared/lib/base-path"

const SIZE_CLASSES = {
  sm: { box: "size-7", img: "size-4" },
  md: { box: "size-8", img: "size-5" },
} as const

export function AppLogo({
  size = "md",
  className,
}: {
  size?: keyof typeof SIZE_CLASSES
  className?: string
}) {
  const styles = SIZE_CLASSES[size]
  return (
    <div
      className={cn(
        "flex shrink-0 items-center justify-center rounded-lg border border-border bg-muted",
        styles.box,
        className
      )}
    >
      <img
        src={withBasePath("/pwa-192x192.png")}
        alt=""
        className={cn("object-contain", styles.img)}
      />
    </div>
  )
}
