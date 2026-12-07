import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { rejected, resolved } from '../test-helpers'
import type { Schedule } from './api'
import { SettingsService } from './api'
import WorkSchedule from './WorkSchedule.svelte'

vi.mock('./api', () => ({
  SettingsService: { GetWorkSchedule: vi.fn(), SetWorkSchedule: vi.fn() },
}))

const get = vi.mocked(SettingsService.GetWorkSchedule)
const set = vi.mocked(SettingsService.SetWorkSchedule)

const saved: Schedule = { start: '09:00', end: '17:00', days: [1, 2, 3, 4, 5] }

beforeEach(() => {
  vi.clearAllMocks()
  get.mockImplementation(() => resolved(saved))
  set.mockImplementation((s) => resolved(s))
})
afterEach(cleanup)

describe('WorkSchedule', () => {
  it('shows the saved hours and days and reports them to the page', async () => {
    const onchange = vi.fn()
    render(WorkSchedule, { onchange })

    expect(await screen.findByLabelText('From')).toHaveValue('09:00')
    expect(screen.getByLabelText('To')).toHaveValue('17:00')
    expect(screen.getByRole('button', { name: 'Friday' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Saturday' })).toHaveAttribute(
      'aria-pressed',
      'false',
    )
    expect(onchange).toHaveBeenCalledWith(saved)
  })

  it('saves a changed start time straight away', async () => {
    const onchange = vi.fn()
    render(WorkSchedule, { onchange })
    await fireEvent.change(await screen.findByLabelText('From'), { target: { value: '08:30' } })

    await waitFor(() =>
      expect(set).toHaveBeenCalledWith({ start: '08:30', end: '17:00', days: [1, 2, 3, 4, 5] }),
    )
    await waitFor(() =>
      expect(onchange).toHaveBeenLastCalledWith({
        start: '08:30',
        end: '17:00',
        days: [1, 2, 3, 4, 5],
      }),
    )
  })

  it('saves a changed end time and a toggled day', async () => {
    render(WorkSchedule, {})
    await fireEvent.change(await screen.findByLabelText('To'), { target: { value: '16:00' } })
    await waitFor(() => expect(set).toHaveBeenLastCalledWith({ ...saved, end: '16:00' }))

    await fireEvent.click(screen.getByRole('button', { name: 'Saturday' }))
    await waitFor(() =>
      expect(set).toHaveBeenLastCalledWith({
        start: '09:00',
        end: '16:00',
        days: [1, 2, 3, 4, 5, 6],
      }),
    )
  })

  it('explains a rejection and shows what is actually saved again', async () => {
    set.mockImplementation(() => rejected(new Error('work hours must end after they start')))
    render(WorkSchedule, {})
    const from = await screen.findByLabelText('From')
    await fireEvent.change(from, { target: { value: '18:00' } })

    expect(await screen.findByRole('alert')).toHaveTextContent('must end after they start')
    await waitFor(() => expect(screen.getByLabelText('From')).toHaveValue('09:00'))
  })

  it('shows a load error', async () => {
    get.mockImplementation(() => rejected(new Error('no connection')))
    render(WorkSchedule, {})
    expect(await screen.findByRole('alert')).toHaveTextContent('no connection')
  })
})
