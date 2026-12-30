import { useState } from 'react'
import Combobox from '../components/Combobox.tsx'
import { countries } from './countries.ts'

const options = countries.map((country) => ({ item: country }))

// CountryField finds a country while typing. It submits the
// two-letter country code as country_code.
function CountryField({ code, error }: { code?: string; error?: string }) {
  const [picked, setPicked] = useState(() => countries.find((c) => c.id === code))

  return (
    <Combobox label="Country" name="country_code" options={options} picked={picked} onPick={setPicked} optional>
      {error && <span className="text-red-600">{error}</span>}
    </Combobox>
  )
}

export default CountryField
