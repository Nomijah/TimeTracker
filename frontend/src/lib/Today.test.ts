import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Day, Project } from './api'
import { EntryService } from './api'
import { shiftDate, todayISO } from './dates'
import Today from './Today.svelte'

vi.mock('./api', () => ({
  EntryService: { Add: vi.fn(), Update: vi.fn(), Delete: vi.fn(), ListDay: vi.fn() },
  ProjectService: {},
}))

const work: Project = { id: 1, name: 'Work', color: '#4f7cff', archived: false }
const listDay = vi.mocked(EntryService.ListDay)

// The bindings return Wails' CancellablePromise; a plain Promise is enough for
// the component, so cast the mock's return value to satisfy the type.
const resolved = <T>(value: T) => Promise.resolve(value) as unknown as ReturnType<typeof listDay>
const del = vi.mocked(EntryService.Delete)

function dayOf(date: string, ...mins: number[]): Day {
  return {
    date,
    totalMinutes: mins.reduce((a, b) => a + b, 0),
    entries: mins.map((m, i) => ({
      id: i + 1,
      projectId: 1,
      projectName: 'Work',
      projectColor: '#4f7cff',
      date,
      start: `0${9 + i}:00`,
      end: `0${9 + i}:${String(m % 60).padStart(2, '0')}`,
      minutes: m,
      note: i === 0 ? 'planning' : '',
    })),
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  listDay.mockImplementation((d) => resolved(dayOf(d, 90, 60)))
})
afterEach(cleanup)

const view = () => render(Today, { projects: [work], onneedproject: vi.fn() })

describe('Today', () => {
  it("loads today's entries and shows the daily total", async () => {
    view()
    await waitFor(() => expect(listDay).toHaveBeenCalledWith(todayISO()))
    expect(await screen.findByText('planning')).toBeInTheDocument()
    expect(screen.getByTestId('day-total')).toHaveTextContent('2h 30m')
  })

  it('moves between days and back to today', async () => {
    view()
    await screen.findByText('planning')

    await fireEvent.click(screen.getByRole('button', { name: 'Previous day' }))
    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith(shiftDate(todayISO(), -1)))

    await fireEvent.click(screen.getByRole('button', { name: 'Next day' }))
    await fireEvent.click(screen.getByRole('button', { name: 'Next day' }))
    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith(shiftDate(todayISO(), 1)))

    await fireEvent.click(screen.getByRole('button', { name: 'Back to today' }))
    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith(todayISO()))
  })

  it('says so when the day is empty', async () => {
    listDay.mockImplementation((d) => resolved({ date: d, totalMinutes: 0, entries: [] }))
    view()
    expect(await screen.findByText('Nothing logged on this day.')).toBeInTheDocument()
    expect(screen.getByTestId('day-total')).toHaveTextContent('0m')
  })

  it('asks for confirmation before deleting, and can back out', async () => {
    view()
    await screen.findByText('planning')

    const first = screen.getAllByRole('listitem')[0]
    await fireEvent.click(within(first).getByRole('button', { name: 'Delete' }))
    expect(del).not.toHaveBeenCalled()

    await fireEvent.click(within(first).getByRole('button', { name: 'No' }))
    expect(del).not.toHaveBeenCalled()
    expect(within(first).getByRole('button', { name: 'Delete' })).toBeInTheDocument()
  })

  it('deletes after confirmation and reloads the day', async () => {
    del.mockResolvedValue(undefined)
    view()
    await screen.findByText('planning')
    const loadsBefore = listDay.mock.calls.length

    const first = screen.getAllByRole('listitem')[0]
    await fireEvent.click(within(first).getByRole('button', { name: 'Delete' }))
    await fireEvent.click(within(first).getByRole('button', { name: 'Yes' }))

    await waitFor(() => expect(del).toHaveBeenCalledWith(1))
    await waitFor(() => expect(listDay.mock.calls.length).toBeGreaterThan(loadsBefore))
  })

  it('switches the form to edit mode and back', async () => {
    view()
    await screen.findByText('planning')

    await fireEvent.click(
      within(screen.getAllByRole('listitem')[0]).getByRole('button', { name: 'Edit' }),
    )
    expect(screen.getByRole('button', { name: 'Save changes' })).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('button', { name: 'Add entry' })).toBeInTheDocument()
  })

  it('shows a load error', async () => {
    listDay.mockRejectedValue(new Error('database is locked'))
    view()
    expect(await screen.findByRole('alert')).toHaveTextContent('database is locked')
  })
})

describe('Today when the window is shown', () => {
  afterEach(() => vi.useRealTimers())

  const at = (y: number, m: number, d: number, hh: number, mm: number) =>
    new Date(y, m - 1, d, hh, mm)

  it('focuses the When field', async () => {
    const { component } = view()
    await screen.findByText('planning')
    component.shown()
    expect(screen.getByLabelText('When')).toHaveFocus()
  })

  it('moves "today" forward when midnight has passed while it was open', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(at(2026, 12, 1, 23, 59))
    const { component } = view()
    await waitFor(() => expect(listDay).toHaveBeenCalledWith('2026-12-01'))
    expect(screen.getByRole('heading', { name: 'Today' })).toBeInTheDocument()

    vi.setSystemTime(at(2026, 12, 2, 0, 1))
    component.shown()

    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith('2026-12-02'))
    expect(screen.getByRole('heading', { name: 'Today' })).toBeInTheDocument()
    expect(screen.getByText('Wed, 2 Dec 2026')).toBeInTheDocument()
  })

  it('leaves a past day alone when midnight passes, and "Back to today" then goes to the new today', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(at(2026, 12, 1, 23, 59))
    const { component } = view()
    await waitFor(() => expect(listDay).toHaveBeenCalledWith('2026-12-01'))

    await fireEvent.click(screen.getByRole('button', { name: 'Previous day' }))
    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith('2026-11-30'))

    vi.setSystemTime(at(2026, 12, 2, 0, 1))
    component.shown()
    expect(listDay).toHaveBeenLastCalledWith('2026-11-30')

    await fireEvent.click(screen.getByRole('button', { name: 'Back to today' }))
    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith('2026-12-02'))
  })

  it('jumps back to today and focuses the form when a reminder is clicked', async () => {
    const { component } = view()
    await screen.findByText('planning')
    await fireEvent.click(screen.getByRole('button', { name: 'Previous day' }))
    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith(shiftDate(todayISO(), -1)))

    await component.showToday()

    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith(todayISO()))
    expect(screen.getByLabelText('When')).toHaveFocus()
    expect(screen.queryByRole('button', { name: 'Back to today' })).not.toBeInTheDocument()
  })
})
