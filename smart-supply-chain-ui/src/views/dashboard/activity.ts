export interface ActivitySeries {
  name: string
  color: string
  data: number[]
}

/** 按本地自然日汇总，避免 UTC 日期和夏令时造成跨日偏移 */
export function recentDays(count: number, now: Date) {
  return Array.from({ length: count }, (_, index) =>
    new Date(now.getFullYear(), now.getMonth(), now.getDate() - count + 1 + index),
  )
}

export function countByDay(days: Date[], times: Array<string | null>) {
  const totals = new Map(days.map(day => [day.getTime(), 0]))
  for (const time of times) {
    if (!time) continue
    const date = new Date(time).setHours(0, 0, 0, 0)
    const count = totals.get(date)
    if (count !== undefined) totals.set(date, count + 1)
  }
  return Array.from(totals.values())
}
