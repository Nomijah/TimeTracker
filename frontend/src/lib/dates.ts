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
