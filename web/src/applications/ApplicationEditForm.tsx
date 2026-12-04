import type { SubmitEvent } from 'react'
import { ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import CompanyField from './CompanyField.tsx'
import { useUpdateApplication } from './useUpdateApplication.ts'

type Application = components['schemas']['Application']

function ApplicationEditForm({ application, onDone }: { application: Application; onDone: () => void }) {
  const mutation = useUpdateApplication(application.id)

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    mutation.mutate(
      {
        company_id: Number(fields.get('company_id')),
        role: String(fields.get('role')),
      },
      { onSuccess: onDone },
    )
  }

  const fieldErrors = mutation.error instanceof ProblemError ? mutation.error.problem.errors : undefined

  return (
    <form onSubmit={handleSubmit} className="flex flex-wrap items-start gap-3 py-2">
      <CompanyField company={application.company} error={fieldErrors?.company_id} />
      <label className="flex flex-col gap-1 text-sm">
        Role
        <input name="role" defaultValue={application.role} className="rounded border px-2 py-1" />
        {fieldErrors?.role && <span className="text-red-600">{fieldErrors.role}</span>}
      </label>
      <button
        type="submit"
        disabled={mutation.isPending}
        className="mt-6 rounded bg-black px-4 py-1 text-white disabled:opacity-50"
      >
        Save
      </button>
      <button type="button" onClick={onDone} className="mt-6 rounded border px-4 py-1">
        Cancel
      </button>
      {mutation.error && <p className="w-full text-red-600">{mutation.error.message}</p>}
    </form>
  )
}

export default ApplicationEditForm
