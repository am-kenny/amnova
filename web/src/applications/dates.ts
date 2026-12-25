// localDate returns the date as YYYY-MM-DD in local time, the format of a date input.
export function localDate(date: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

// startOfDay returns local midnight of a YYYY-MM-DD day as an API date-time.
export function startOfDay(day: string): string {
  return new Date(`${day}T00:00`).toISOString()
}

// fullDays returns the full days from an API date-time to now, in milliseconds since the epoch.
export function fullDays(from: string, now: number): number {
  return Math.floor((now - new Date(from).getTime()) / (24 * 60 * 60 * 1000))
}
