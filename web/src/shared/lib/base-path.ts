const TUNNEL_PREFIX_RE = /^(\/t\/[^/]+)/

export function getBasePath(): string {
  const match = window.location.pathname.match(TUNNEL_PREFIX_RE)
  return match ? match[1] : ""
}

export function withBasePath(path: string): string {
  const base = getBasePath()
  if (!base) return path
  return `${base}${path.startsWith("/") ? path : `/${path}`}`
}

export function wsUrl(path: string): string {
  const proto = window.location.protocol === "https:" ? "wss:" : "ws:"
  return `${proto}//${window.location.host}${withBasePath(path)}`
}
