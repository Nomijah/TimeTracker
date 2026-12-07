// Dates are plain "YYYY-MM-DD" strings in local time, matching what Go stores.

const pad = (n: number) => String(n).padStart(2, '0')

function toISO(d: Date): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

function fromISO(iso: string): Date {
  const [y, m, d] = iso.split('-').map(Number)
  return new Date(y, m - 1, d)
}

/** Today's local date. `now` is injectable for tests. */
export function todayISO(now: Date = new Date()): string {
  return toISO(now)
}

/** Moves a date by whole days. Uses local calendar math, so DST can't skip a day. */
export function shiftDate(iso: string, days: number): string {
  const d = fromISO(iso)
  d.setDate(d.getDate() + days)
  return toISO(d)
}

/** "Tue, 1 Dec 2026" in the user's locale. */
export function formatDay(iso: string, locale?: string): string {
  return fromISO(iso).toLocaleDateString(locale, {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

/** Reads a local time with seconds, "2026-12-01T09:00:12". */
export function parseLocal(iso: string): Date {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})$/.exec(iso)
  if (!m) throw new Error(`not a local time: ${iso}`)
  const [y, mo, d, h, mi, s] = m.slice(1).map(Number)
  return new Date(y, mo - 1, d, h, mi, s)
}

/** When a timer started, for a person: "09:12", "yesterday 22:10", or the date and time. */
export function describeStart(startedAt: string, now: Date = new Date()): string {
  const start = parseLocal(startedAt)
  const clock = `${pad(start.getHours())}:${pad(start.getMinutes())}`
  const day = toISO(start)
  const today = toISO(now)
  if (day === today) return clock
  if (day === shiftDate(today, -1)) return `yesterday ${clock}`
  return `${formatDay(day)} ${clock}`
}
