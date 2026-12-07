import { describe, expect, it } from 'vitest'
import { describeStart, formatDay, parseLocal, shiftDate, todayISO } from './dates'
import { errorMessage } from './errors'
import { formatElapsed, formatMinutes } from './format'
import { nextColor, PALETTE } from './palette'

describe('dates', () => {
  it('formats today in local time', () => {
    expect(todayISO(new Date(2026, 11, 1, 23, 59))).toBe('2026-12-01')
    expect(todayISO(new Date(2026, 0, 5, 0, 0))).toBe('2026-01-05')
  })

  it('shifts across month and year boundaries', () => {
    expect(shiftDate('2026-12-01', -1)).toBe('2026-11-30')
    expect(shiftDate('2026-12-31', 1)).toBe('2027-01-01')
    expect(shiftDate('2028-02-28', 1)).toBe('2028-02-29')
    expect(shiftDate('2026-03-01', 0)).toBe('2026-03-01')
  })

  it('does not skip or repeat a day around DST changes', () => {
    let d = '2026-03-20'
    const seen = new Set<string>()
    for (let i = 0; i < 20; i++) {
      seen.add(d)
      d = shiftDate(d, 1)
    }
    expect(seen.size).toBe(20)
    expect(d).toBe('2026-04-09')
  })

  it('formats a day with weekday and year', () => {
    expect(formatDay('2026-12-01', 'en-GB')).toBe('Tue, 1 Dec 2026')
  })
})

describe('formatMinutes', () => {
  it('matches the Go formatter', () => {
    expect(formatMinutes(150)).toBe('2h 30m')
    expect(formatMinutes(120)).toBe('2h')
    expect(formatMinutes(45)).toBe('45m')
    expect(formatMinutes(0)).toBe('0m')
    expect(formatMinutes(61)).toBe('1h 1m')
  })
})

describe('nextColor', () => {
  it('picks the first unused color, ignoring case', () => {
    expect(nextColor([])).toBe(PALETTE[0])
    expect(nextColor([PALETTE[0].toUpperCase()])).toBe(PALETTE[1])
  })

  it('wraps around when every color is used', () => {
    expect(nextColor([...PALETTE])).toBe(PALETTE[0])
  })
})

describe('errorMessage', () => {
  it('extracts a message from errors and strings', () => {
    expect(errorMessage(new Error('boom'))).toBe('boom')
    expect(errorMessage('plain')).toBe('plain')
  })

  it('falls back for anything else', () => {
    expect(errorMessage(undefined)).toBe('Something went wrong')
    expect(errorMessage(new Error(''))).toBe('Something went wrong')
    expect(errorMessage({})).toBe('Something went wrong')
  })
})

describe('formatElapsed', () => {
  it('shows hours, minutes and seconds', () => {
    expect(formatElapsed(0)).toBe('0:00:00')
    expect(formatElapsed(999)).toBe('0:00:00')
    expect(formatElapsed(1000)).toBe('0:00:01')
    expect(formatElapsed(61_000)).toBe('0:01:01')
    expect(formatElapsed(3_723_000)).toBe('1:02:03')
    expect(formatElapsed(36_000_000)).toBe('10:00:00')
  })

  it('does not go negative if the clock moved back', () => {
    expect(formatElapsed(-5000)).toBe('0:00:00')
  })
})

describe('parseLocal', () => {
  it('reads a local time with seconds', () => {
    const d = parseLocal('2026-12-01T09:05:07')
    expect([
      d.getFullYear(),
      d.getMonth(),
      d.getDate(),
      d.getHours(),
      d.getMinutes(),
      d.getSeconds(),
    ]).toEqual([2026, 11, 1, 9, 5, 7])
  })

  it('rejects anything else', () => {
    expect(() => parseLocal('2026-12-01T09:05')).toThrow()
    expect(() => parseLocal('2026-12-01 09:05:07')).toThrow()
    expect(() => parseLocal('')).toThrow()
  })
})

describe('describeStart', () => {
  const now = new Date(2026, 11, 3, 8, 0, 0) // Thu 3 Dec 2026

  it('says just the time for today', () => {
    expect(describeStart('2026-12-03T06:10:00', now)).toBe('06:10')
  })

  it('says "yesterday" for the day before, even across a month boundary', () => {
    expect(describeStart('2026-12-02T22:10:30', now)).toBe('yesterday 22:10')
    expect(describeStart('2026-11-30T23:00:00', new Date(2026, 11, 1, 1, 0))).toBe(
      'yesterday 23:00',
    )
  })

  it('gives the date for anything older', () => {
    expect(describeStart('2026-11-29T22:10:00', now)).toBe(`${formatDay('2026-11-29')} 22:10`)
  })
})
