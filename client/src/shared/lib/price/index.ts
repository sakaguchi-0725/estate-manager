export function formatYen(yen: number): string {
  if (yen >= 10000) return `${yen / 10000}万円`
  if (yen >= 1000) return `${yen / 1000}千円`
  return `${yen}円`
}
