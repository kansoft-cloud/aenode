export function formatDelaySec(sec?: number): string {
  const val = Math.max(0, Math.round((sec ?? 0) * 1000) / 1000)
  return `${val}s`
}
