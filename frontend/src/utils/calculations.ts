export function calculatePercentageChange(from: number, to: number): number {
  if (from === 0) {
    return to === 0 ? 0 : 100
  }
  return ((to - from) / from) * 100
}
