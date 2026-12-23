import { createFileRoute } from '@tanstack/react-router'
import PersonList from '../../people/PersonList.tsx'

export const Route = createFileRoute('/_app/people')({
  component: People,
})

function People() {
  return <PersonList />
}
