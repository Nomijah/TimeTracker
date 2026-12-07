import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Day, Project } from './api'
import { EntryService, onTimerChanged, TimerService } from './api'
import { rejected, resolved } from '../test-helpers'
import { formatDay, shiftDate, todayISO } from './dates'
import Today from './Today.svelte'

vi.mock('./api', () => ({
  EntryService: { Add: vi.fn(), Update: vi.fn(), Delete: vi.fn(), ListDay: vi.fn() },
  ProjectService: {},
  TimerService: {
    Current: vi.fn(),
    Start: vi.fn(),
    Stop: vi.fn(),
    Discard: vi.fn(),
    KeepRunning: vi.fn(),
    StopAtMidnight: vi.fn(),
    Pause: vi.fn(),
    Resume: vi.fn(),
  },
  onTimerChanged: vi.fn(),
}))

const work: Project = { id: 1, name: 'Work', color: '#4f7cff', archived: false }
const listDay = vi.mocked(EntryService.ListDay)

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

const timers = vi.mocked(TimerService)
const subscribe = vi.mocked(onTimerChanged)

beforeEach(() => {
  vi.clearAllMocks()
  listDay.mockImplementation((d) => resolved(dayOf(d, 90, 60)))
  timers.Current.mockImplementation(() => resolved(null))
  subscribe.mockImplementation(() => () => {})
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
    expect(screen.getByText(formatDay('2026-12-02'))).toBeInTheDocument()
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

const running = {
  projectId: 1,
  projectName: 'Work',
  projectColor: '#4f7cff',
  startedAt: `${todayISO()}T09:00:00`,
  paused: false,
  runStartedAt: `${todayISO()}T09:00:00`,
  workedSeconds: 0,
  note: 'planning',
  needsAnswer: false,
}
const pausedTimer = { ...running, paused: true, runStartedAt: '', workedSeconds: 3600 }

describe('Today and the timer', () => {
  it('shows no banner when no timer is running', async () => {
    view()
    await screen.findByText('planning')
    expect(screen.queryByRole('group', { name: 'Running timer' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Start timer/ })).toBeEnabled()
  })

  it('shows a timer that is already running when the window opens', async () => {
    timers.Current.mockImplementation(() => resolved(running))
    view()
    expect(await screen.findByRole('group', { name: 'Running timer' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Start timer/ })).toBeDisabled()
  })

  it('starts a timer from the entry form and shows it', async () => {
    timers.Start.mockImplementation(() => resolved(running))
    view()
    await screen.findByText('planning')
    timers.Current.mockImplementation(() => resolved(running)) // what Go will say after the start

    await fireEvent.input(screen.getByLabelText('Note'), { target: { value: 'planning' } })
    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))

    await waitFor(() => expect(timers.Start).toHaveBeenCalledWith(1, 'planning', ''))
    expect(await screen.findByRole('group', { name: 'Running timer' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Start timer/ })).toBeDisabled()
  })

  it('shows the reason when Go refuses to start a timer', async () => {
    timers.Start.mockImplementation(() =>
      rejected(new Error('a timer is already running on Work; stop it first')),
    )
    view()
    await screen.findByText('planning')
    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))
    expect(await screen.findByRole('alert')).toHaveTextContent('already running')
  })

  it('stops the timer and reloads the day so the new entry appears', async () => {
    timers.Current.mockImplementationOnce(() => resolved(running))
    timers.Stop.mockImplementation(() =>
      resolved({
        saved: [{ id: 9, date: todayISO(), start: '09:00', end: '10:00', minutes: 60 }],
        discarded: false,
      }),
    )
    view()
    await screen.findByRole('group', { name: 'Running timer' })
    const loads = listDay.mock.calls.length

    await fireEvent.click(screen.getByRole('button', { name: 'Stop timer' }))

    await waitFor(() => expect(timers.Stop).toHaveBeenCalledOnce())
    await waitFor(() => expect(listDay.mock.calls.length).toBeGreaterThan(loads))
    await waitFor(() =>
      expect(screen.queryByRole('group', { name: 'Running timer' })).not.toBeInTheDocument(),
    )
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('says so when a timer ran for under a minute and nothing was saved', async () => {
    timers.Current.mockImplementationOnce(() => resolved(running))
    timers.Stop.mockImplementation(() => resolved({ saved: [], discarded: true }))
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Stop timer' }))
    expect(await screen.findByRole('status')).toHaveTextContent('Less than a minute was recorded')
  })

  it('shows an error if stopping fails, and keeps showing the timer', async () => {
    timers.Current.mockImplementation(() => resolved(running))
    timers.Stop.mockImplementation(() => rejected(new Error('database is locked')))
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Stop timer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('database is locked')
    expect(screen.getByRole('group', { name: 'Running timer' })).toBeInTheDocument()
  })

  it('discards after confirmation', async () => {
    timers.Current.mockImplementationOnce(() => resolved(running))
    timers.Discard.mockImplementation(() => resolved(undefined))
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Discard' }))
    expect(timers.Discard).not.toHaveBeenCalled()
    await fireEvent.click(screen.getByRole('button', { name: 'Yes' }))
    await waitFor(() => expect(timers.Discard).toHaveBeenCalledOnce())
  })

  it('answers the midnight question', async () => {
    timers.Current.mockImplementation(() => resolved({ ...running, needsAnswer: true }))
    timers.KeepRunning.mockImplementation(() => resolved(undefined))
    timers.StopAtMidnight.mockImplementation(() => resolved({ saved: [], discarded: false }))
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Keep running' }))
    await waitFor(() => expect(timers.KeepRunning).toHaveBeenCalledOnce())

    await fireEvent.click(screen.getByRole('button', { name: 'Stop at midnight' }))
    await waitFor(() => expect(timers.StopAtMidnight).toHaveBeenCalledOnce())
    expect(timers.Stop).not.toHaveBeenCalled()
  })

  it('follows a timer that Go changed by itself, like the automatic stop', async () => {
    let changed: () => void = () => {}
    const unsubscribe = vi.fn()
    subscribe.mockImplementation((cb) => {
      changed = cb
      return unsubscribe
    })
    timers.Current.mockImplementationOnce(() => resolved(running))
    const { unmount } = view()
    await screen.findByRole('group', { name: 'Running timer' })
    const loads = listDay.mock.calls.length

    // Go stops the timer at the end of the work day and tells the window.
    timers.Current.mockImplementation(() => resolved(null))
    changed()

    await waitFor(() =>
      expect(screen.queryByRole('group', { name: 'Running timer' })).not.toBeInTheDocument(),
    )
    await waitFor(() => expect(listDay.mock.calls.length).toBeGreaterThan(loads)) // and the new entry shows

    unmount()
    expect(unsubscribe).toHaveBeenCalled()
  })
})

describe('Today and a paused timer', () => {
  it('pauses a running timer and then shows it as paused', async () => {
    timers.Current.mockImplementationOnce(() => resolved(running))
    timers.Pause.mockImplementation(() => resolved(pausedTimer))
    view()
    await screen.findByRole('group', { name: 'Running timer' })
    timers.Current.mockImplementation(() => resolved(pausedTimer)) // what Go will say after the pause

    await fireEvent.click(screen.getByRole('button', { name: 'Pause' }))

    await waitFor(() => expect(timers.Pause).toHaveBeenCalledOnce())
    expect(await screen.findByRole('button', { name: 'Resume' })).toBeInTheDocument()
    expect(screen.getByText('paused')).toBeInTheDocument()
    expect(screen.getByRole('timer', { name: 'Elapsed time' })).toHaveTextContent('1:00:00')
  })

  it('resumes a paused timer', async () => {
    timers.Current.mockImplementationOnce(() => resolved(pausedTimer))
    timers.Resume.mockImplementation(() => resolved(running))
    view()
    timers.Current.mockImplementation(() => resolved(running))

    await fireEvent.click(await screen.findByRole('button', { name: 'Resume' }))

    await waitFor(() => expect(timers.Resume).toHaveBeenCalledOnce())
    expect(await screen.findByRole('button', { name: 'Pause' })).toBeInTheDocument()
  })

  it('will not start a second timer while one is paused', async () => {
    timers.Current.mockImplementation(() => resolved(pausedTimer))
    view()
    await screen.findByRole('button', { name: 'Resume' })
    expect(screen.getByRole('button', { name: /Start timer/ })).toBeDisabled()
  })

  it('stops a paused timer and reloads the day', async () => {
    timers.Current.mockImplementationOnce(() => resolved(pausedTimer))
    timers.Stop.mockImplementation(() =>
      resolved({
        saved: [{ id: 1, date: todayISO(), start: '09:00', end: '10:00', minutes: 60 }],
        discarded: false,
      }),
    )
    view()
    await screen.findByRole('button', { name: 'Resume' })
    const loads = listDay.mock.calls.length

    await fireEvent.click(screen.getByRole('button', { name: 'Stop timer' }))

    await waitFor(() => expect(timers.Stop).toHaveBeenCalledOnce())
    await waitFor(() => expect(listDay.mock.calls.length).toBeGreaterThan(loads))
    await waitFor(() =>
      expect(screen.queryByRole('group', { name: 'Running timer' })).not.toBeInTheDocument(),
    )
  })

  it('shows why pausing failed', async () => {
    timers.Current.mockImplementation(() => resolved(running))
    timers.Pause.mockImplementation(() => rejected(new Error('the timer is already paused')))
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Pause' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('already paused')
  })
})

describe('Today starting a timer from an earlier time', () => {
  it('passes what is typed in When to Go as the start time', async () => {
    timers.Start.mockImplementation(() => resolved(running))
    view()
    await screen.findByText('planning')
    timers.Current.mockImplementation(() => resolved(running))

    await fireEvent.input(screen.getByLabelText('When'), { target: { value: '9' } })
    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))

    await waitFor(() => expect(timers.Start).toHaveBeenCalledWith(1, '', '9'))
    expect(await screen.findByRole('group', { name: 'Running timer' })).toBeInTheDocument()
  })

  it("shows Go's reason when the time can't be used, and starts nothing", async () => {
    timers.Start.mockImplementation(() =>
      rejected(new Error("09:00 hasn't happened yet (it is 08:12)")),
    )
    view()
    await screen.findByText('planning')
    await fireEvent.input(screen.getByLabelText('When'), { target: { value: '9' } })
    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))

    expect(await screen.findByRole('alert')).toHaveTextContent("hasn't happened yet")
    expect(screen.queryByRole('group', { name: 'Running timer' })).not.toBeInTheDocument()
  })
})

describe('where the timer is shown', () => {
  it('is the first thing in the day view, above the date navigation', async () => {
    timers.Current.mockImplementation(() => resolved(running))
    const { container } = view()
    const banner = await screen.findByRole('group', { name: 'Running timer' })

    expect(container.querySelector('section')?.firstElementChild).toBe(banner)
    const previousDay = screen.getByRole('button', { name: 'Previous day' })
    expect(
      banner.compareDocumentPosition(previousDay) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
  })

  it('is above the entry form too, and the day view starts with the date when no timer runs', async () => {
    const { container } = view()
    await screen.findByText('planning')
    expect(container.querySelector('section')?.firstElementChild).toHaveClass('daynav')
  })

  it('keeps its place when it is paused', async () => {
    timers.Current.mockImplementation(() => resolved(pausedTimer))
    const { container } = view()
    const banner = await screen.findByRole('group', { name: 'Running timer' })
    expect(container.querySelector('section')?.firstElementChild).toBe(banner)
  })
})
