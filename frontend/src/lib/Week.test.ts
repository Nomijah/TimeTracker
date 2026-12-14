import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { EntryService, onTimerChanged } from './api'
import type { Week as WeekData } from './api'
import { shiftDate, todayISO } from './dates'
import { resolved } from '../test-helpers'
import Week from './Week.svelte'

vi.mock('./api', () => ({
  EntryService: { ListWeek: vi.fn() },
  onTimerChanged: vi.fn(),
}))

const listWeek = vi.mocked(EntryService.ListWeek)

function weekOf(date: string, projects: WeekData['projects'] = []): WeekData {
  const d = new Date(date + 'T00:00:00')
  const monday = shiftDate(date, -((d.getDay() + 6) % 7))
  const days = Array.from({ length: 7 }, (_, i) => shiftDate(monday, i))
  const dayTotals = days.map((_, i) => projects.reduce((n, p) => n + p.minutes[i], 0))
  return {
    start: days[0],
    end: days[6],
    days,
    projects,
    dayTotals,
    totalMinutes: dayTotals.reduce((a, b) => a + b, 0),
  }
}

const alpha = {
  projectId: 1,
  projectName: 'Alpha',
  projectColor: '#4f7cff',
  minutes: [90, 0, 120, 0, 0, 0, 60],
  totalMinutes: 270,
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(onTimerChanged).mockImplementation(() => () => {})
  listWeek.mockImplementation((d) => resolved(weekOf(d, [alpha])))
})
afterEach(cleanup)

describe('Week view', () => {
  it('lists each project under its day, with totals', async () => {
    render(Week)
    const monday = (await screen.findAllByRole('group'))[0]
    expect(within(monday).getByText('Alpha')).toBeInTheDocument()
    expect(within(monday).getAllByText('1h 30m')).toHaveLength(2) // the project and the day total
    const tuesday = screen.getAllByRole('group')[1]
    expect(within(tuesday).queryByText('Alpha')).toBeNull()
    const total = screen.getByRole('group', { name: 'Week total' })
    expect(within(total).getAllByText('4h 30m')).toHaveLength(2)
    expect(listWeek).toHaveBeenCalledWith(todayISO())
  })

  it('moves between weeks and back', async () => {
    render(Week)
    await screen.findByText('This week')
    await fireEvent.click(screen.getByRole('button', { name: 'Previous week' }))
    await screen.findByRole('button', { name: 'Back to this week' })
    expect(listWeek).toHaveBeenLastCalledWith(shiftDate(todayISO(), -7))
    await fireEvent.click(screen.getByRole('button', { name: 'Back to this week' }))
    await screen.findByText('This week')
    expect(listWeek).toHaveBeenLastCalledWith(todayISO())
  })

  it('says so when nothing is logged', async () => {
    listWeek.mockImplementation((d) => resolved(weekOf(d)))
    render(Week)
    expect(await screen.findByText('Nothing logged this week.')).toBeInTheDocument()
  })

  it('reloads when the timer changes', async () => {
    let changed = () => {}
    vi.mocked(onTimerChanged).mockImplementation((cb) => {
      changed = cb
      return () => {}
    })
    render(Week)
    await screen.findByRole('group', { name: 'Week total' })
    changed()
    await vi.waitFor(() => expect(listWeek).toHaveBeenCalledTimes(2))
  })
})
