// The one place the frontend imports the generated Go bindings from, so
// tests can mock a single module.
import { Events } from '@wailsio/runtime'
import {
  LaunchAtLogin as launchAtLoginEvent,
  ShowToday as showTodayEvent,
  WindowShown as windowShownEvent,
} from '../../bindings/events'

export {
  EntryService,
  LaunchService,
  NotifyService,
  ProjectService,
  ReminderService,
  SettingsService,
} from '../../bindings/github.com/Nomijah/TimeTracker/internal/service'
export type {
  Day,
  Entry,
  EntryInput,
  Project,
  ReminderInput,
} from '../../bindings/github.com/Nomijah/TimeTracker/internal/service'
export type {
  Kind,
  Reminder,
  Schedule,
} from '../../bindings/github.com/Nomijah/TimeTracker/internal/reminder'
export type { Scheme } from '../../bindings/github.com/Nomijah/TimeTracker/internal/theme'

/** Calls back whenever launch-at-login changes (e.g. from the tray menu). Returns an unsubscribe function. */
export function onLaunchAtLoginChanged(callback: (enabled: boolean) => void): () => void {
  return Events.On(launchAtLoginEvent, (event) => callback(Boolean(event.data)))
}

/** Calls back when a reminder was clicked: show today's entry form. */
export function onShowToday(callback: () => void): () => void {
  return Events.On(showTodayEvent, () => callback())
}

/** Calls back whenever the window is shown (e.g. the popover opens). */
export function onWindowShown(callback: () => void): () => void {
  return Events.On(windowShownEvent, () => callback())
}
