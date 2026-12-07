import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { rejected, resolved } from '../test-helpers'
import type { Reminder, Schedule } from './api'
import { NotifyService, ReminderService } from './api'
import Reminders from './Reminders.svelte'

vi.mock('./api', () => ({
  ReminderService: {
    List: vi.fn(),
    Add: vi.fn(),
    Update: vi.fn(),
    SetEnabled: vi.fn(),
    Delete: vi.fn(),
  },
  NotifyService: { SendTestNotification: vi.fn() },
}))

const list = vi.mocked(ReminderService.List)
const add = vi.mocked(ReminderService.Add)
const update = vi.mocked(ReminderService.Update)
const setEnabled = vi.mocked(ReminderService.SetEnabled)
const del = vi.mocked(ReminderService.Delete)
const sendTest = vi.mocked(NotifyService.SendTestNotification)

const work: Schedule = { start: '09:00', end: '17:00', days: [1, 2, 3, 4, 5] }

const lunch: Reminder = {
  id: 1,
  kind: 'scheduled' as Reminder['kind'],
  time: '11:45',
  weekdays: [1, 2, 3, 4, 5],
  idleMinutes: 0,
  enabled: true,
}
const idle: Reminder = {
  id: 2,
  kind: 'idle' as Reminder['kind'],
  time: '',
  weekdays: [],
  idleMinutes: 120,
  enabled: false,
}

beforeEach(() => {
  vi.clearAllMocks()
  list.mockImplementation(() => resolved([lunch, idle]))
  add.mockImplementation(() => resolved(lunch))
  update.mockImplementation(() => resolved(lunch))
  setEnabled.mockImplementation((id, enabled) =>
    resolved({ ...(id === 1 ? lunch : idle), enabled }),
  )
  del.mockImplementation(() => resolved(undefined))
  sendTest.mockImplementation(() => resolved(undefined))
})
afterEach(cleanup)

const view = (schedule: Schedule | null = work) => render(Reminders, { schedule })

describe('reminder list', () => {
  it('describes each reminder and whether it is on', async () => {
    view()
    expect(await screen.findByText('11:45 · Mon–Fri')).toBeInTheDocument()
    expect(screen.getByText('After 2h without logging')).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Enabled: 11:45 · Mon–Fri' })).toBeChecked()
    expect(
      screen.getByRole('checkbox', { name: 'Enabled: After 2h without logging' }),
    ).not.toBeChecked()
  })

  it('says so when there are none', async () => {
    list.mockImplementation(() => resolved([]))
    view()
    expect(await screen.findByText('No reminders yet.')).toBeInTheDocument()
  })

  it("warns about a reminder that can't fire within the work hours", async () => {
    list.mockImplementation(() => resolved([{ ...lunch, time: '17:30' }]))
    view()
    expect(
      await screen.findByText(/Outside your working hours \(09:00–17:00\)/),
    ).toBeInTheDocument()
  })

  it('does not warn when the reminder is inside the work hours', async () => {
    view()
    await screen.findByText('11:45 · Mon–Fri')
    expect(screen.queryByText(/won't fire/)).not.toBeInTheDocument()
  })

  it('turns a reminder on and off', async () => {
    view()
    await fireEvent.click(
      await screen.findByRole('checkbox', { name: 'Enabled: After 2h without logging' }),
    )
    await waitFor(() => expect(setEnabled).toHaveBeenCalledWith(2, true))

    await fireEvent.click(screen.getByRole('checkbox', { name: 'Enabled: 11:45 · Mon–Fri' }))
    await waitFor(() => expect(setEnabled).toHaveBeenCalledWith(1, false))
  })

  it('shows an error and restores the saved state when toggling fails', async () => {
    setEnabled.mockImplementation(() => rejected(new Error('database is locked')))
    view()
    const box = await screen.findByRole('checkbox', { name: 'Enabled: 11:45 · Mon–Fri' })
    await fireEvent.click(box)
    expect(await screen.findByRole('alert')).toHaveTextContent('database is locked')
    await waitFor(() => expect(box).toBeChecked())
  })

  it('shows a load error', async () => {
    list.mockImplementation(() => rejected(new Error('no connection')))
    view()
    expect(await screen.findByRole('alert')).toHaveTextContent('no connection')
  })
})

describe('adding and editing', () => {
  it('adds a reminder at a set time', async () => {
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Add a reminder' }))
    expect(screen.getByRole('radio', { name: 'At a set time' })).toBeChecked()

    await fireEvent.input(screen.getByLabelText('Time'), { target: { value: '10:15' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Saturday' })) // adds to Mon–Fri
    await fireEvent.click(screen.getByRole('button', { name: 'Add reminder' }))

    await waitFor(() =>
      expect(add).toHaveBeenCalledWith({
        kind: 'scheduled',
        time: '10:15',
        weekdays: [1, 2, 3, 4, 5, 6],
        idleMinutes: 0,
      }),
    )
    // The form closes and the list reloads.
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: 'Add reminder' })).not.toBeInTheDocument(),
    )
    expect(list.mock.calls.length).toBeGreaterThan(1)
  })

  it('adds an inactivity reminder', async () => {
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Add a reminder' }))
    await fireEvent.click(screen.getByRole('radio', { name: 'When nothing is logged for a while' }))
    expect(screen.queryByLabelText('Time')).not.toBeInTheDocument()

    await fireEvent.change(screen.getByLabelText('Remind me after'), { target: { value: '90' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Add reminder' }))

    await waitFor(() =>
      expect(add).toHaveBeenCalledWith({ kind: 'idle', time: '', weekdays: [], idleMinutes: 90 }),
    )
  })

  it('edits an existing reminder, prefilled', async () => {
    view()
    const row = (await screen.findByText('11:45 · Mon–Fri')).closest('li')!
    await fireEvent.click(within(row).getByRole('button', { name: 'Edit' }))

    expect(screen.getByLabelText('Time')).toHaveValue('11:45')
    expect(screen.getByRole('button', { name: 'Wednesday' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    expect(screen.getByRole('button', { name: 'Saturday' })).toHaveAttribute(
      'aria-pressed',
      'false',
    )

    await fireEvent.input(screen.getByLabelText('Time'), { target: { value: '12:00' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(update).toHaveBeenCalledWith(1, {
        kind: 'scheduled',
        time: '12:00',
        weekdays: [1, 2, 3, 4, 5],
        idleMinutes: 0,
      }),
    )
  })

  it('edits an inactivity reminder with its saved idle time selected', async () => {
    view()
    const row = (await screen.findByText('After 2h without logging')).closest('li')!
    await fireEvent.click(within(row).getByRole('button', { name: 'Edit' }))
    expect(screen.getByRole('radio', { name: 'When nothing is logged for a while' })).toBeChecked()
    expect(screen.getByLabelText('Remind me after')).toHaveValue('120')
  })

  it('shows the validation message from Go and keeps the form open', async () => {
    add.mockImplementation(() => rejected(new Error('choose at least one weekday')))
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Add a reminder' }))
    await fireEvent.click(screen.getByRole('button', { name: 'Add reminder' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('choose at least one weekday')
    expect(screen.getByRole('button', { name: 'Add reminder' })).toBeInTheDocument()
  })

  it('cancels without saving', async () => {
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Add a reminder' }))
    await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('button', { name: 'Add a reminder' })).toBeInTheDocument()
    expect(add).not.toHaveBeenCalled()
  })
})

describe('deleting', () => {
  it('asks first, and can back out', async () => {
    view()
    const row = (await screen.findByText('11:45 · Mon–Fri')).closest('li')!
    await fireEvent.click(within(row).getByRole('button', { name: 'Delete' }))
    expect(del).not.toHaveBeenCalled()
    await fireEvent.click(within(row).getByRole('button', { name: 'No' }))
    expect(del).not.toHaveBeenCalled()
  })

  it('deletes after confirmation and reloads', async () => {
    view()
    const row = (await screen.findByText('11:45 · Mon–Fri')).closest('li')!
    const loads = list.mock.calls.length
    await fireEvent.click(within(row).getByRole('button', { name: 'Delete' }))
    await fireEvent.click(within(row).getByRole('button', { name: 'Yes' }))
    await waitFor(() => expect(del).toHaveBeenCalledWith(1))
    await waitFor(() => expect(list.mock.calls.length).toBeGreaterThan(loads))
  })
})

describe('test notification', () => {
  it('sends one and says so', async () => {
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Send a test notification' }))
    expect(await screen.findByRole('status')).toHaveTextContent('Sent')
    expect(sendTest).toHaveBeenCalled()
  })

  it('shows why it could not be sent', async () => {
    sendTest.mockImplementation(() =>
      rejected(new Error('notifications are turned off for TimeTracker')),
    )
    view()
    await fireEvent.click(await screen.findByRole('button', { name: 'Send a test notification' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('turned off')
  })
})
