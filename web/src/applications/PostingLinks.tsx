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

// PostingLinks shows each posting as a link named after its host.
function PostingLinks({ postings }: { postings: Posting[] }) {
  if (postings.length === 0) return <span className="text-gray-400">-</span>

  return (
    <span className="flex flex-wrap gap-1">
      {postings.map((posting) => (
        <a
          key={posting.id}
          href={posting.url}
          target="_blank"
          rel="noopener noreferrer"
          title={posting.url}
          className="inline-flex items-center gap-1 rounded px-1.5 hover:bg-gray-100"
        >
          <span className="truncate">{hostOf(posting.url)}</span>
          <ExternalLink className="size-4" />
        </a>
      ))}
    </span>
  )
}

export default PostingLinks
