import { UserCheck } from 'lucide-react'
import { useState } from 'react'
import type { components } from '../api/schema'
import Combobox from '../components/Combobox.tsx'
import type { Option } from '../components/Combobox.tsx'
import { usePeople } from './usePeople.ts'

type CompanyRef = components['schemas']['CompanyRef']
type Person = components['schemas']['Person']
type PersonRef = components['schemas']['PersonRef']

// referrerOptions lists the people at the company first.
function referrerOptions(people: Person[], company?: CompanyRef): Option[] {
  const colleagues = people.filter((p) => company && p.company?.id === company.id)
  const others = people.filter((p) => !colleagues.includes(p))

  const option = (p: Person, group?: string, companyName?: string): Option => ({
    item: { id: p.id, name: p.name },
    group,
    detail: (
      <>
        {companyName && <span className="text-gray-500"> ({companyName})</span>}
        {p.is_referrer && (
          <UserCheck role="img" aria-label="Agreed to refer me" className="ml-1.5 inline size-3.5 text-green-700" />
        )}
      </>
    ),
  })

  return [
    ...colleagues.map((p) => option(p, `At ${company?.name}`)),
    ...others.map((p) => option(p, colleagues.length > 0 ? 'Other' : undefined, p.company?.name)),
  ]
}

// ReferrerField finds the person who referred an application. It submits
// their id as referred_by, empty for nobody.
function ReferrerField({ person, company, error }: { person?: PersonRef; company?: CompanyRef; error?: string }) {
  const people = usePeople()
  const [picked, setPicked] = useState(person)

  return (
    <Combobox
      label="Referred by"
      name="referred_by"
      options={referrerOptions(people.data ?? [], company)}
      picked={picked}
      onPick={setPicked}
      optional
    >
      {people.error && <span className="text-red-600">Could not load people: {people.error.message}</span>}
      {error && <span className="text-red-600">{error}</span>}
    </Combobox>
  )
}

export default ReferrerField
