export function formatUptime(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return "00:00"
  const total = Math.floor(seconds)
  const days = Math.floor(total / 86400)
  const hours = Math.floor((total % 86400) / 3600)
  const mins = Math.floor((total % 3600) / 60)
  const secs = total % 60
  const pad = (n: number) => String(n).padStart(2, "0")

  if (days > 0) return `${pad(days)}:${pad(hours)}:${pad(mins)}:${pad(secs)}`
  if (hours > 0) return `${pad(hours)}:${pad(mins)}:${pad(secs)}`
  return `${pad(mins)}:${pad(secs)}`
}

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 B"
  const units = ["B", "KB", "MB", "GB", "TB"]
  const idx = Math.min(
    Math.floor(Math.log(bytes) / Math.log(1024)),
    units.length - 1
  )
  const value = bytes / 1024 ** idx
  return `${value >= 10 || idx === 0 ? value.toFixed(0) : value.toFixed(1)} ${units[idx]}`
}

export function formatBytesMinKB(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 KB"
  const kb = bytes / 1024
  if (kb < 0.1) return "< 0.1 KB"
  if (kb < 1) return `${kb.toFixed(1)} KB`
  const units = ["KB", "MB", "GB", "TB"]
  const idx = Math.min(
    Math.floor(Math.log(kb) / Math.log(1024)),
    units.length - 1
  )
  const value = kb / 1024 ** idx
  return `${value >= 10 ? value.toFixed(0) : value.toFixed(1)} ${units[idx]}`
}

export function formatRate(bytesPerSec: number): string {
  return `${formatBytes(bytesPerSec)}/s`
}

export function formatTimeShort(iso: string, locale: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ""
  return new Intl.DateTimeFormat(locale === "vi" ? "vi-VN" : "en-US", {
    hour: "2-digit",
    minute: "2-digit",
  }).format(date)
}

export function formatDateTimeShort(iso: string, locale: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ""
  return new Intl.DateTimeFormat(locale === "vi" ? "vi-VN" : "en-US", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date)
}

export function formatDateTimeFull(iso: string, locale: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ""
  return new Intl.DateTimeFormat(locale === "vi" ? "vi-VN" : "en-US", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  }).format(date)
}

export function formatRelativeTime(
  iso: string,
  locale: string,
  nowMs = Date.now()
): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ""
  const diffSec = Math.max(0, Math.floor((nowMs - date.getTime()) / 1000))
  const isVi = locale === "vi"

  if (diffSec < 60) return isVi ? "Vừa xong" : "Just now"
  if (diffSec < 3600) {
    const mins = Math.floor(diffSec / 60)
    return isVi ? `${mins} phút trước` : `${mins}m ago`
  }
  if (diffSec < 86400) {
    const hours = Math.floor(diffSec / 3600)
    return isVi ? `${hours} giờ trước` : `${hours}h ago`
  }
  if (diffSec < 7 * 86400) {
    const days = Math.floor(diffSec / 86400)
    return isVi ? `${days} ngày trước` : `${days}d ago`
  }
  return formatDateTimeShort(iso, locale)
}

function formatCentis(centis: number, locale: string, fixed: boolean): string {
  const whole = Math.floor(centis / 100)
  const frac = String(centis % 100).padStart(2, "0")
  const sep = locale === "vi" ? "," : "."
  if (fixed) return `${whole}${sep}${frac}`
  const trimmed = frac.replace(/0+$/, "")
  return trimmed ? `${whole}${sep}${trimmed}` : String(whole)
}

export function formatDurationMs(ms: number, locale: string, precise = false): string {
  if (!Number.isFinite(ms) || ms < 0) return "0 ms"
  const wholeMs = Math.floor(ms)
  if (wholeMs < 1000) return `${wholeMs} ms`

  const totalCentis = Math.floor(wholeMs / 10)
  if (totalCentis < 6000) {
    const numStr = formatCentis(totalCentis, locale, precise)
    return locale === "vi" ? `${numStr} giây` : `${numStr}s`
  }

  const mins = Math.floor(totalCentis / 6000)
  const remCentis = totalCentis % 6000
  if (remCentis === 0) {
    return locale === "vi" ? `${mins} phút` : `${mins}m`
  }
  const secStr = formatCentis(remCentis, locale, precise)
  return locale === "vi" ? `${mins} phút ${secStr} giây` : `${mins}m ${secStr}s`
}
