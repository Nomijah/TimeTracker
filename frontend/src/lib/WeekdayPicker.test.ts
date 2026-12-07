import { cleanup, fireEvent, render, screen } from '@testing-library/svelte'
import { afterEach, describe, expect, it, vi } from 'vitest'
import WeekdayPicker from './WeekdayPicker.svelte'

afterEach(cleanup)

describe('WeekdayPicker', () => {
  it('shows which days are selected', () => {
    render(WeekdayPicker, { value: [1, 3], label: 'Days', onchange: vi.fn() })
    expect(screen.getByRole('group', { name: 'Days' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Monday' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Tuesday' })).toHaveAttribute('aria-pressed', 'false')
    expect(screen.getByRole('button', { name: 'Wednesday' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    expect(screen.getAllByRole('button')).toHaveLength(7)
  })

  it('adds a day in order and removes one', async () => {
    const onchange = vi.fn()
    render(WeekdayPicker, { value: [1, 5], label: 'Days', onchange })

    await fireEvent.click(screen.getByRole('button', { name: 'Wednesday' }))
    expect(onchange).toHaveBeenLastCalledWith([1, 3, 5])

    await fireEvent.click(screen.getByRole('button', { name: 'Monday' }))
    expect(onchange).toHaveBeenLastCalledWith([5])
  })

  it('can empty the selection (Go decides whether that is allowed)', async () => {
    const onchange = vi.fn()
    render(WeekdayPicker, { value: [2], label: 'Days', onchange })
    await fireEvent.click(screen.getByRole('button', { name: 'Tuesday' }))
    expect(onchange).toHaveBeenCalledWith([])
  })
})
