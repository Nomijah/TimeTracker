// The one place the frontend imports the generated Go bindings from, so
// tests can mock a single module.
export {
  EntryService,
  ProjectService,
} from '../../bindings/github.com/Nomijah/TimeTracker/internal/service'
export type {
  Day,
  Entry,
  EntryInput,
  Project,
} from '../../bindings/github.com/Nomijah/TimeTracker/internal/service'
