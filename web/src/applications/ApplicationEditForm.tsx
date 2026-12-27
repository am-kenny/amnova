import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import CompanyField from '../companies/CompanyField.tsx'
import NotesField from '../components/NotesField.tsx'
import ReferrerField from '../people/ReferrerField.tsx'
import { localDate, startOfDay } from './dates.ts'
import PostingEditor from './PostingEditor.tsx'
import { useUpdateApplication } from './useUpdateApplication.ts'

type Application = components['schemas']['Application']

function ApplicationEditForm({ application, onDone }: { application: Application; onDone: () => void }) {
  const mutation = useUpdateApplication(application.id)
  const [company, setCompany] = useState<Application['company'] | undefined>(application.company)
  const [today] = useState(() => localDate(new Date()))
  const appliedDay = application.applied_at ? localDate(new Date(application.applied_at)) : undefined

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const day = fields.get('applied_at')
    const referrer = fields.get('referred_by')
    mutation.mutate(
      {
        company_id: Number(fields.get('company_id')),
        role: String(fields.get('role')),
        // Only a changed day is sent, so an unchanged date keeps its exact time
        applied_at: typeof day === 'string' && day !== appliedDay ? startOfDay(day) : undefined,
        referred_by: referrer ? Number(referrer) : null,
        notes: String(fields.get('notes')),
      },
      { onSuccess: onDone },
    )
  }

  const fieldErrors = mutation.error instanceof ProblemError ? mutation.error.problem.errors : undefined

  return (
    <>
      <form onSubmit={handleSubmit} className="flex flex-wrap items-start gap-3 py-2">
        <CompanyField company={application.company} error={fieldErrors?.company_id} onPick={setCompany} />
        <label className="flex flex-col gap-1 text-sm">
          Role
          <input name="role" defaultValue={application.role} className="rounded border px-2 py-1" />
          {fieldErrors?.role && <span className="text-red-600">{fieldErrors.role}</span>}
        </label>
        {application.status !== 'saved' && (
          <label className="flex flex-col gap-1 text-sm">
            Applied on
            <input
              type="date"
              name="applied_at"
              defaultValue={appliedDay}
              max={today}
              required
              className="rounded border px-2 py-1"
            />
            {fieldErrors?.applied_at && <span className="text-red-600">{fieldErrors.applied_at}</span>}
          </label>
        )}
        <ReferrerField person={application.referred_by} company={company} error={fieldErrors?.referred_by} />
        <NotesField notes={application.notes} error={fieldErrors?.notes} />
        <div className="flex gap-3">
          <button
            type="submit"
            disabled={mutation.isPending}
            className="rounded bg-black px-4 py-1 text-white disabled:opacity-50"
          >
            Save
          </button>
          <button type="button" onClick={onDone} className="rounded border px-4 py-1">
            Cancel
          </button>
        </div>
        {mutation.error && <p className="w-full text-red-600">{mutation.error.message}</p>}
      </form>
      <PostingEditor application={application} />
    </>
  )
}

export default ApplicationEditForm
