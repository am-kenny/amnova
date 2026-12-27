import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import CompanyField from '../companies/CompanyField.tsx'
import NotesField from '../components/NotesField.tsx'
import ReferrerField from '../people/ReferrerField.tsx'
import { localDate, startOfDay } from './dates.ts'

type ApplicationInput = components['schemas']['ApplicationInput']
type CompanyRef = components['schemas']['CompanyRef']
type InputStatus = ApplicationInput['status']

// appliedAt turns the picked day into the API's applied_at. Today is left
// out, so the server records the current time instead of midnight.
function appliedAt(day: string): string | undefined {
  if (!day || day === localDate(new Date())) return undefined
  return startOfDay(day)
}

function ApplicationForm() {
  const [formKey, setFormKey] = useState(0)
  const [status, setStatus] = useState<InputStatus>('applied')
  const [company, setCompany] = useState<CompanyRef>()
  // Read once per form, as rendering must not depend on the clock
  const [today, setToday] = useState(() => localDate(new Date()))
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: async (input: ApplicationInput) => {
      const { data, error } = await api.POST('/applications', { body: input })
      if (error) throw new ProblemError(error)
      return data
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['applications'] }),
  })

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const url = String(fields.get('url'))
    const referrer = fields.get('referred_by')
    mutation.mutate(
      {
        company_id: Number(fields.get('company_id')),
        role: String(fields.get('role')),
        status,
        applied_at: status === 'applied' ? appliedAt(String(fields.get('applied_at'))) : undefined,
        referred_by: referrer ? Number(referrer) : undefined,
        notes: String(fields.get('notes')),
        postings: url ? [{ url }] : [],
      },
      {
        onSuccess: () => {
          setFormKey((key) => key + 1)
          setStatus('applied')
          setCompany(undefined)
          setToday(localDate(new Date()))
        },
      },
    )
  }

  const fieldErrors = mutation.error instanceof ProblemError ? mutation.error.problem.errors : undefined

  return (
    <form key={formKey} onSubmit={handleSubmit} className="mb-8 flex flex-wrap items-start gap-3">
      <CompanyField error={fieldErrors?.company_id} onPick={setCompany} />
      <label className="flex flex-col gap-1 text-sm">
        Role
        <input name="role" className="rounded border px-2 py-1" />
        {fieldErrors?.role && <span className="text-red-600">{fieldErrors.role}</span>}
      </label>
      <label className="flex flex-col gap-1 text-sm">
        Job URL
        <input
          type="url"
          name="url"
          pattern="https?://.+"
          placeholder="https://"
          className="w-72 rounded border px-2 py-1"
        />
        {fieldErrors?.['postings.0.url'] && <span className="text-red-600">{fieldErrors['postings.0.url']}</span>}
      </label>
      <label className="flex flex-col gap-1 text-sm">
        Status
        <select
          name="status"
          value={status}
          onChange={(event) => setStatus(event.target.value as InputStatus)}
          className="rounded border px-2 py-1"
        >
          <option value="saved">Saved</option>
          <option value="applied">Applied</option>
        </select>
      </label>
      {status === 'applied' && (
        <label className="flex flex-col gap-1 text-sm">
          Applied on
          <input
            type="date"
            name="applied_at"
            defaultValue={today}
            max={today}
            required
            className="rounded border px-2 py-1"
          />
          {fieldErrors?.applied_at && <span className="text-red-600">{fieldErrors.applied_at}</span>}
        </label>
      )}
      <ReferrerField company={company} error={fieldErrors?.referred_by} />
      <NotesField error={fieldErrors?.notes} />
      <button
        type="submit"
        disabled={mutation.isPending}
        className="rounded bg-black px-4 py-1 text-white disabled:opacity-50"
      >
        Add
      </button>
      {mutation.error && <p className="w-full text-red-600">{mutation.error.message}</p>}
    </form>
  )
}

export default ApplicationForm
