import ApplicationForm from './applications/ApplicationForm.tsx'
import ApplicationList from './applications/ApplicationList.tsx'

function App() {
  return (
    <main className="mx-auto max-w-5xl p-6">
      <h1 className="mb-6 text-3xl font-semibold">AmNova</h1>
      <ApplicationForm />
      <ApplicationList />
    </main>
  )
}

export default App
