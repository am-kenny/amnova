import { createFileRoute } from '@tanstack/react-router'
import ApplicationForm from '../../applications/ApplicationForm.tsx'
import ApplicationList from '../../applications/ApplicationList.tsx'

export const Route = createFileRoute('/_app/')({
  component: Applications,
})

function Applications() {
  return (
    <>
      <ApplicationForm />
      <ApplicationList />
    </>
  )
}
