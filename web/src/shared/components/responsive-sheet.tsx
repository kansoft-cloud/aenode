import * as React from "react"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
} from "@/components/ui/drawer"
import { cn } from "@/lib/utils"

interface ResponsiveSheetProps {
  open: boolean
  onClose: () => void
  title: string
  description?: string
  size?: "sm" | "md" | "lg" | "full"
  footer?: React.ReactNode
  onKeyDown?: React.KeyboardEventHandler<HTMLDivElement>
  contentClassName?: string
  children: React.ReactNode
}

const SIZE_CLASSES: Record<NonNullable<ResponsiveSheetProps["size"]>, string> = {
  sm: "sm:max-w-md",
  md: "sm:max-w-lg",
  lg: "sm:max-w-2xl",
  full: "sm:max-w-2xl",
}

function useIsDesktop(): boolean {
  const [isDesktop, setIsDesktop] = React.useState(() =>
    typeof window !== "undefined"
      ? window.matchMedia("(min-width: 640px)").matches
      : true
  )

  React.useEffect(() => {
    const mq = window.matchMedia("(min-width: 640px)")
    const onChange = () => setIsDesktop(mq.matches)
    mq.addEventListener("change", onChange)
    return () => mq.removeEventListener("change", onChange)
  }, [])

  return isDesktop
}

/**
 * Composes shadcn Dialog on desktop and Drawer on mobile.
 */
export function ResponsiveSheet({
  open,
  onClose,
  title,
  description,
  size = "md",
  footer,
  onKeyDown,
  contentClassName,
  children,
}: ResponsiveSheetProps) {
  const isDesktop = useIsDesktop()

  const preventComboboxOutside = (e: { target: EventTarget | null; preventDefault: () => void }) => {
    if (
      e.target instanceof Element &&
      e.target.closest('[data-slot="combobox-content"]')
    ) {
      e.preventDefault()
    }
  }

  if (isDesktop) {
    return (
      <Dialog open={open} onOpenChange={(next) => !next && onClose()}>
        <DialogContent
          className={cn(
            "flex max-h-[85dvh] flex-col",
            SIZE_CLASSES[size],
            contentClassName
          )}
          onKeyDown={onKeyDown}
          onPointerDownOutside={preventComboboxOutside}
          onInteractOutside={preventComboboxOutside}
          onFocusOutside={preventComboboxOutside}
        >
          <DialogHeader>
            <DialogTitle className="text-base font-semibold">{title}</DialogTitle>
            {description ? (
              <DialogDescription>{description}</DialogDescription>
            ) : (
              <DialogDescription className="sr-only">{title}</DialogDescription>
            )}
          </DialogHeader>
          <div className="-mx-2 -my-1.5 min-h-0 flex-1 overflow-y-auto px-2 py-1.5">{children}</div>
          {footer && <DialogFooter>{footer}</DialogFooter>}
        </DialogContent>
      </Dialog>
    )
  }

  return (
    <Drawer
      open={open}
      repositionInputs={false}
      onOpenChange={(next) => !next && onClose()}
    >
      <DrawerContent
        className={cn(size === "full" ? "h-[92dvh]" : "max-h-[90dvh]", contentClassName)}
        onKeyDown={onKeyDown}
      >
        <DrawerHeader className="text-left">
          <DrawerTitle className="text-base font-semibold">{title}</DrawerTitle>
          {description ? (
            <DrawerDescription>{description}</DrawerDescription>
          ) : (
            <DrawerDescription className="sr-only">{title}</DrawerDescription>
          )}
        </DrawerHeader>
        <div className="min-h-0 flex-1 overflow-y-auto px-4 pt-1 pb-4">{children}</div>
        {footer && <DrawerFooter className="pt-2 pb-2">{footer}</DrawerFooter>}
      </DrawerContent>
    </Drawer>
  )
}
