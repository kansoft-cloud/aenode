export function isFullAccess(perms: Record<string, string> | undefined): boolean {
  return perms?.["*"] === "*" || perms?.["*"] === "manage"
}

export function hasPermission(
  perms: Record<string, string> | undefined,
  resource: string,
  action: "read" | "operate" | "manage" = "read"
): boolean {
  if (!perms) return false
  if (isFullAccess(perms)) return true
  const val = perms[resource]
  if (!val || val === "none") return false
  if (val === "*" || val === "manage") return true
  if (action === "operate") return val === "operate"
  if (action === "read") return val === "read" || val === "operate"
  return false
}
