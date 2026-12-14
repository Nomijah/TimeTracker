import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.svelte'
import {
  EntryService,
  onShowToday,
  onTimerChanged,
  onWindowShown,
  ProjectService,
  TimerService,
} from './lib/api'
import { todayISO } from './lib/dates'
import { resolved } from './test-helpers'

vi.mock('./lib/api', () => ({
  ProjectService: { List: vi.fn() },
  EntryService: {
    ListDay: vi.fn(),
    ListWeek: vi.fn(),
    Add: vi.fn(),
    Update: vi.fn(),
    Delete: vi.fn(),
  },
  SettingsService: {},
  LaunchService: {},
  ReminderService: {},
  NotifyService: {},
  TimerService: { Current: vi.fn() },
  onTimerChanged: vi.fn(),
  onShowToday: vi.fn(),
  onWindowShown: vi.fn(),
  onLaunchAtLoginChanged: vi.fn(),
}))

const listDay = vi.mocked(EntryService.ListDay)
const projects = vi.mocked(ProjectService.List)
const subscribeToday = vi.mocked(onShowToday)
const subscribeShown = vi.mocked(onWindowShown)

let showToday: () => void
let windowShown: () => void
const unsubscribe = vi.fn()

beforeEach(() => {
  vi.clearAllMocks()
  projects.mockImplementation(() =>
    resolved([{ id: 1, name: 'Work', color: '#4f7cff', archived: false }]),
  )
  listDay.mockImplementation((d) => resolved({ date: d, totalMinutes: 0, entries: [] }))
  vi.mocked(TimerService.Current).mockImplementation(() => resolved(null))
  vi.mocked(onTimerChanged).mockImplementation(() => () => {})
  subscribeToday.mockImplementation((cb) => {
    showToday = cb
    return unsubscribe
  })
  subscribeShown.mockImplementation((cb) => {
    windowShown = cb
    return unsubscribe
  })
})
afterEach(cleanup)

describe('App navigation', () => {
  it('has a tab for every view', async () => {
    render(App)
    await screen.findByLabelText('When')
    const tabs = screen.getByRole('navigation', { name: 'Views' })
    expect(
      within(tabs)
        .getAllByRole('button')
        .map((b) => b.textContent?.trim()),
    ).toEqual(['Day', 'Week', 'Projects', 'Settings'])
  })

  it('opens each view from its tab', async () => {
    render(App)
    await screen.findByLabelText('When')
    expect(screen.getByRole('button', { name: 'Day' })).toHaveAttribute('aria-current', 'page')

    vi.mocked(EntryService.ListWeek).mockImplementation(() =>
      resolved({
        start: '2026-12-14',
        end: '2026-12-20',
        days: [],
        projects: [],
        dayTotals: [],
        totalMinutes: 0,
      }),
    )
    await fireEvent.click(screen.getByRole('button', { name: 'Week' }))
    expect(screen.getByRole('button', { name: 'Week' })).toHaveAttribute('aria-current', 'page')
    expect(await screen.findByLabelText('Week summary')).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: 'Projects' }))
    expect(screen.getByRole('button', { name: 'Projects' })).toHaveAttribute('aria-current', 'page')
    expect(screen.getByText('New project')).toBeInTheDocument()

    // Settings shows all of its sections (its own data loads separately).
    await fireEvent.click(screen.getByRole('button', { name: 'Settings' }))
    expect(screen.getByRole('button', { name: 'Settings' })).toHaveAttribute('aria-current', 'page')
    for (const heading of ['Startup', 'Work hours', 'Reminders', 'Color scheme']) {
      expect(screen.getByRole('heading', { name: heading })).toBeInTheDocument()
    }

    await fireEvent.click(screen.getByRole('button', { name: 'Day' }))
    expect(await screen.findByLabelText('When')).toBeInTheDocument()
  })
})

describe('App and the native window', () => {
  it('focuses the entry form whenever the window is shown', async () => {
    render(App)
    const when = await screen.findByLabelText('When')
    when.blur()
    expect(when).not.toHaveFocus()

    windowShown()
    await waitFor(() => expect(screen.getByLabelText('When')).toHaveFocus())
  })

  it('leaves other views alone when the window is shown', async () => {
    render(App)
    await screen.findByLabelText('When')
    await fireEvent.click(screen.getByRole('button', { name: 'Projects' }))
    expect(screen.queryByLabelText('When')).not.toBeInTheDocument()

    windowShown()
    expect(screen.queryByLabelText('When')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Projects' })).toHaveAttribute('aria-current', 'page')
  })

  it("opens today's entry form from any view when a reminder is clicked", async () => {
    render(App)
    await screen.findByLabelText('When')
    await fireEvent.click(screen.getByRole('button', { name: 'Projects' }))
    expect(screen.queryByLabelText('When')).not.toBeInTheDocument()

    showToday()

    const when = await screen.findByLabelText('When')
    await waitFor(() => expect(when).toHaveFocus())
    expect(screen.getByRole('button', { name: 'Day' })).toHaveAttribute('aria-current', 'page')
    await waitFor(() => expect(listDay).toHaveBeenLastCalledWith(todayISO()))
  })

  it('stops listening when it is closed', async () => {
    const view = render(App)
    await screen.findByLabelText('When')
    view.unmount()
    expect(unsubscribe).toHaveBeenCalledTimes(2)
  })
})
