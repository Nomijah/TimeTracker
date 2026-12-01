/** A readable message from whatever a failed binding call rejected with. */
export function errorMessage(e: unknown): string {
  if (e instanceof Error && e.message) return e.message
  if (typeof e === 'string' && e) return e
  return 'Something went wrong'
}
