import { iso31661 } from 'iso-3166'

const names = new Intl.DisplayNames(['en'], { type: 'region' })

// countries lists all ISO countries with their two-letter code as id, sorted by name.
export const countries = iso31661
  .map(({ alpha2 }) => ({ id: alpha2, name: names.of(alpha2) ?? alpha2 }))
  .sort((a, b) => a.name.localeCompare(b.name, 'en'))
