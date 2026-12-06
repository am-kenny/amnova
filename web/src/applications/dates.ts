// localDate returns the date as YYYY-MM-DD in local time, the format of a date input.
export function localDate(date: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

// startOfDay returns local midnight of a YYYY-MM-DD day as an API date-time.
export function startOfDay(day: string): string {
  return new Date(`${day}T00:00`).toISOString()
}
