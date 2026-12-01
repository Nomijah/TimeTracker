/** The small fixed palette projects pick their color from. */
export const PALETTE = [
  '#4f7cff',
  '#ff5a4d',
  '#ff2d72',
  '#f5a524',
  '#3ecf8e',
  '#22c1c3',
  '#a370f7',
  '#9aa6c0',
] as const

/** The first palette color not already in use, or the first one when all are. */
export function nextColor(used: string[]): string {
  const taken = new Set(used.map((c) => c.toLowerCase()))
  return PALETTE.find((c) => !taken.has(c)) ?? PALETTE[0]
}
