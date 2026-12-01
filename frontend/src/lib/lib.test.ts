import { describe, expect, it } from 'vitest'
import { formatDay, shiftDate, todayISO } from './dates'
import { errorMessage } from './errors'
import { formatMinutes } from './format'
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
