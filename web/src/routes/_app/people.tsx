import { createFileRoute } from '@tanstack/react-router'
import PersonForm from '../../people/PersonForm.tsx'
import PersonList from '../../people/PersonList.tsx'

export const Route = createFileRoute('/_app/people')({
  component: People,
})

function People() {
  return (
    <div className="flex flex-col gap-8">
      <PersonForm />
      <PersonList />
    </div>
  )
}
