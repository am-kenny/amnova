import { ExternalLink } from 'lucide-react'
import type { components } from '../api/schema'

type Posting = components['schemas']['Posting']

// hostOf returns the host a posting links to
function hostOf(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, '')
  } catch {
    return url
  }
}

// PostingLink shows one posting as a link named after its host.
function PostingLink({ posting }: { posting: Posting }) {
  return (
    <a
      href={posting.url}
      target="_blank"
      rel="noopener noreferrer"
      title={posting.url}
      className="inline-flex items-center gap-1 rounded px-1.5 hover:bg-gray-100"
    >
      <span className="truncate">{hostOf(posting.url)}</span>
      <ExternalLink className="size-4" />
    </a>
  )
}

// PostingLinks shows the main posting and opens the others in a dropdown over the table.
function PostingLinks({ postings }: { postings: Posting[] }) {
  if (postings.length === 0) return <span className="text-gray-400">-</span>

  const [main, ...others] = postings
  // Every row needs its own names, so each dropdown opens under its own row
  const dropdownId = `links-${main.id}`
  const anchorName = `--links-${main.id}`

  return (
    <span className="flex items-center gap-1" style={{ anchorName }}>
      <PostingLink posting={main} />
      {others.length > 0 && (
        <>
          <button
            type="button"
            popoverTarget={dropdownId}
            title={`Show ${others.length} more`}
            className="rounded px-1.5 text-sm text-gray-500 hover:bg-gray-100 hover:text-black"
          >
            +{others.length}
          </button>
          <div
            id={dropdownId}
            popover="auto"
            // Opening a link closes the dropdown
            onClick={(event) => event.currentTarget.hidePopover()}
            style={{
              positionAnchor: anchorName,
              positionArea: 'bottom span-right',
              // Opens above the row when there is no room below it
              positionTryFallbacks: 'flip-block',
            }}
            className="mt-1 flex-col items-start gap-0.5 rounded border bg-white p-1 shadow-md open:flex"
          >
            {others.map((posting) => (
              <PostingLink key={posting.id} posting={posting} />
            ))}
          </div>
        </>
      )}
    </span>
  )
}

export default PostingLinks
