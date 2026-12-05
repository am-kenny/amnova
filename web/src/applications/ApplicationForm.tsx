import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import CompanyField from './CompanyField.tsx'

type ApplicationInput = components['schemas']['ApplicationInput']

function ApplicationForm() {
  const [formKey, setFormKey] = useState(0)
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
    mutation.mutate(
      {
        company_id: Number(fields.get('company_id')),
        role: String(fields.get('role')),
        status: fields.get('status') === 'saved' ? 'saved' : 'applied',
      },
      { onSuccess: () => setFormKey((key) => key + 1) },
    )
  }

  const fieldErrors = mutation.error instanceof ProblemError ? mutation.error.problem.errors : undefined

  return (
    <form key={formKey} onSubmit={handleSubmit} className="mb-8 flex flex-wrap items-start gap-3">
      <CompanyField error={fieldErrors?.company_id} />
      <label className="flex flex-col gap-1 text-sm">
        Role
        <input name="role" className="rounded border px-2 py-1" />
        {fieldErrors?.role && <span className="text-red-600">{fieldErrors.role}</span>}
      </label>
      <label className="flex flex-col gap-1 text-sm">
        Status
        <select name="status" defaultValue="applied" className="rounded border px-2 py-1">
          <option value="saved">Saved</option>
          <option value="applied">Applied</option>
        </select>
      </label>
      <button
        type="submit"
        disabled={mutation.isPending}
        className="mt-6 rounded bg-black px-4 py-1 text-white disabled:opacity-50"
      >
        Add
      </button>
      {mutation.error && <p className="w-full text-red-600">{mutation.error.message}</p>}
    </form>
  )
}

export default ApplicationForm
