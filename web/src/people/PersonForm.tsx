import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import CompanyField from '../companies/CompanyField.tsx'
import { useSavePerson } from './usePeople.ts'

type Person = components['schemas']['Person']

// PersonForm adds a person, or edits one when given a person.
function PersonForm({ person, onDone }: { person?: Person; onDone?: () => void }) {
  const [formKey, setFormKey] = useState(0)
  const mutation = useSavePerson(person?.id)

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const companyId = fields.get('company_id')
    mutation.mutate(
      {
        name: String(fields.get('name')),
        company_id: companyId ? Number(companyId) : undefined,
        email: String(fields.get('email')),
        phone: String(fields.get('phone')),
        linkedin_url: String(fields.get('linkedin_url')),
        notes: String(fields.get('notes')),
        is_referrer: fields.get('is_referrer') === 'on',
      },
      {
        onSuccess: () => {
          setFormKey((key) => key + 1)
          onDone?.()
        },
      },
    )
  }

  const fieldErrors = mutation.error instanceof ProblemError ? mutation.error.problem.errors : undefined

  return (
    <form key={formKey} onSubmit={handleSubmit} className="flex flex-wrap items-start gap-3 py-2">
      <label className="flex flex-col gap-1 text-sm">
        Name
        <input name="name" defaultValue={person?.name} className="rounded border px-2 py-1" />
        {fieldErrors?.name && <span className="text-red-600">{fieldErrors.name}</span>}
      </label>
      <CompanyField company={person?.company} error={fieldErrors?.company_id} optional />
      <label className="flex flex-col gap-1 text-sm">
        Email
        <input type="email" name="email" defaultValue={person?.email} className="rounded border px-2 py-1" />
      </label>
      <label className="flex flex-col gap-1 text-sm">
        Phone
        <input type="tel" name="phone" defaultValue={person?.phone} className="rounded border px-2 py-1" />
      </label>
      <label className="flex flex-col gap-1 text-sm">
        LinkedIn
        <input
          type="url"
          name="linkedin_url"
          pattern="https?://.+"
          placeholder="https://www.linkedin.com/in/"
          defaultValue={person?.linkedin_url}
          className="w-72 rounded border px-2 py-1"
        />
        {fieldErrors?.linkedin_url && <span className="text-red-600">{fieldErrors.linkedin_url}</span>}
      </label>
      <label className="flex w-full flex-col gap-1 text-sm">
        Notes
        <textarea name="notes" rows={2} defaultValue={person?.notes} className="rounded border px-2 py-1" />
      </label>
      <label className="flex items-center gap-2 text-sm">
        <input type="checkbox" name="is_referrer" defaultChecked={person?.is_referrer} />
        Agreed to refer me
      </label>
      <button
        type="submit"
        disabled={mutation.isPending}
        className="rounded bg-black px-4 py-1 text-white disabled:opacity-50"
      >
        {person ? 'Save' : 'Add'}
      </button>
      {person && (
        <button type="button" onClick={onDone} className="rounded border px-4 py-1">
          Cancel
        </button>
      )}
      {mutation.error && <p className="w-full text-red-600">{mutation.error.message}</p>}
    </form>
  )
}

export default PersonForm
