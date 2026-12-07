import type { Reminder, Schedule } from './api'
import { formatMinutes } from './format'

/** Weekday numbers are ISO: Monday = 1 … Sunday = 7. Weeks start on Monday. */
export const WEEKDAYS = [
  { n: 1, short: 'Mo', abbr: 'Mon', name: 'Monday' },
  { n: 2, short: 'Tu', abbr: 'Tue', name: 'Tuesday' },
  { n: 3, short: 'We', abbr: 'Wed', name: 'Wednesday' },
  { n: 4, short: 'Th', abbr: 'Thu', name: 'Thursday' },
  { n: 5, short: 'Fr', abbr: 'Fri', name: 'Friday' },
  { n: 6, short: 'Sa', abbr: 'Sat', name: 'Saturday' },
  { n: 7, short: 'Su', abbr: 'Sun', name: 'Sunday' },
] as const

const abbr = (n: number) => WEEKDAYS[n - 1].abbr

/** "Mon–Fri", "Every day", "Weekends", "Mon, Wed, Fri". */
export function formatDays(days: number[]): string {
  const d = [...new Set(days)].sort((a, b) => a - b)
  if (d.length === 7) return 'Every day'
  if (d.length === 2 && d[0] === 6 && d[1] === 7) return 'Weekends'

  // Collapse runs of three or more consecutive days into "Mon–Wed".
  const parts: string[] = []
  for (let i = 0; i < d.length;) {
    let j = i
    while (j + 1 < d.length && d[j + 1] === d[j] + 1) j++
    if (j - i >= 2) parts.push(`${abbr(d[i])}–${abbr(d[j])}`)
    else for (let k = i; k <= j; k++) parts.push(abbr(d[k]))
    i = j + 1
  }
  return parts.join(', ')
}

/** One line describing a reminder. */
export function describeReminder(r: Reminder): string {
  if (r.kind === 'idle') return `After ${formatMinutes(r.idleMinutes)} without logging`
  return `${r.time} · ${formatDays(r.weekdays ?? [])}`
}

function minutesOf(hhmm: string): number | null {
  const m = /^(\d{1,2}):(\d{2})$/.exec(hhmm)
  return m ? Number(m[1]) * 60 + Number(m[2]) : null
}

/**
 * Why a reminder can never fire given the working hours, or null if it can.
 * Reminders only fire inside working hours on working days, so e.g. one at
 * 17:30 with work ending at 17:00 would silently do nothing.
 */
export function wontFireReason(r: Reminder, schedule: Schedule | null): string | null {
  if (!schedule || r.kind !== 'scheduled') return null
  const at = minutesOf(r.time)
  const start = minutesOf(schedule.start)
  const end = minutesOf(schedule.end)
  if (at !== null && start !== null && end !== null && (at < start || at >= end)) {
    return `Outside your working hours (${schedule.start}–${schedule.end}), so it won't fire.`
  }
  const workDays = schedule.days ?? []
  if (!(r.weekdays ?? []).some((d) => workDays.includes(d))) {
    return "None of its days are working days, so it won't fire."
  }
  return null
}

export const IDLE_PRESETS = [30, 45, 60, 90, 120, 180, 240]

/** The idle-time choices: the presets, plus the current value if it's custom. */
export function idleOptions(current: number): number[] {
  return IDLE_PRESETS.includes(current) || current <= 0
    ? IDLE_PRESETS
    : [...IDLE_PRESETS, current].sort((a, b) => a - b)
}
