import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { Trash } from 'lucide-react'
import { ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import { useCreatePosting, useDeletePosting } from './usePostings.ts'

type Application = components['schemas']['Application']
type Posting = components['schemas']['Posting']

// PostingEditor lists the postings of an application and adds or removes them right away.
function PostingEditor({ application }: { application: Application }) {
  const [formKey, setFormKey] = useState(0)
  const create = useCreatePosting(application.id)
  const remove = useDeletePosting(application.id)

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const url = String(new FormData(event.currentTarget).get('url'))
    create.mutate(url, { onSuccess: () => setFormKey((key) => key + 1) })
  }

  function handleRemove(posting: Posting) {
    if (window.confirm(`Remove ${posting.url}?`)) {
      remove.mutate(posting.id)
    }
  }

  // A field error is more precise than the problem title
  const createError =
    create.error instanceof ProblemError ? (create.error.problem.errors?.url ?? create.error.message) : create.error?.message

  return (
    <div className="flex flex-col gap-2 pb-3 text-sm">
      <span>Job links</span>
      {application.postings.length > 0 && (
        <ul className="flex flex-col gap-1">
          {application.postings.map((posting) => (
            <li key={posting.id} className="flex items-center gap-3">
              <a href={posting.url} target="_blank" rel="noopener noreferrer" className="max-w-xl truncate underline">
                {posting.url}
              </a>
              <button
                type="button"
                onClick={() => handleRemove(posting)}
                disabled={remove.isPending}
                title="Remove link"
                className="rounded p-1 text-gray-500 hover:bg-red-50 hover:text-red-600 disabled:opacity-50"
              >
                <Trash className="size-4" />
              </button>
            </li>
          ))}
        </ul>
      )}
      <form key={formKey} onSubmit={handleSubmit} className="flex gap-2">
        <input
          type="url"
          name="url"
          pattern="https?://.+"
          required
          placeholder="https://"
          className="w-72 rounded border px-2 py-1"
        />
        <button type="submit" disabled={create.isPending} className="rounded border px-3 py-1 disabled:opacity-50">
          Add link
        </button>
      </form>
      {createError && <p className="text-red-600">{createError}</p>}
      {remove.error && <p className="text-red-600">{remove.error.message}</p>}
    </div>
  )
}

export default PostingEditor
