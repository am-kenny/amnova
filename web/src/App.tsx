import ApplicationForm from './applications/ApplicationForm.tsx'
import ApplicationList from './applications/ApplicationList.tsx'
import LoginForm from './auth/LoginForm.tsx'
import LogoutButton from './auth/LogoutButton.tsx'
import { useLoggedIn } from './auth/session.ts'

function App() {
  const loggedIn = useLoggedIn()
  if (!loggedIn) return <LoginForm />

  return (
    <main className="mx-auto max-w-5xl p-6">
      <header className="mb-6 flex items-center justify-between">
        <h1 className="text-3xl font-semibold">AmNova</h1>
        <LogoutButton />
      </header>
      <ApplicationForm />
      <ApplicationList />
    </main>
  )
}

export default App
