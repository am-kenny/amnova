import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useId, useState } from 'react'
import type { KeyboardEvent } from 'react'
import { api, ProblemError } from '../api/client.ts'
import type { components } from '../api/schema'
import { useCompanies } from './useCompanies.ts'

type Company = components['schemas']['Company']
type CompanyRef = components['schemas']['CompanyRef']

// Option is a company to pick, or a name to add as a new company.
type Option = { company: CompanyRef } | { newName: string }

// companyOptions returns the companies matching text, ignoring case like the
// unique names on the server, and offers a new company when none matches exactly.
function companyOptions(companies: Company[], text: string): Option[] {
  const query = text.trim().toLowerCase()
  const matches = companies.filter((c) => c.name.toLowerCase().includes(query))

  const options: Option[] = matches.map((c) => ({ company: { id: c.id, name: c.name } }))
  if (query && !matches.some((c) => c.name.toLowerCase() === query)) {
    options.push({ newName: text.trim() })
  }
  return options
}

// CompanyField finds a company while typing or adds a new one, and submits
// the picked company's id as company_id, empty until one is picked.
// An optional field also clears the company when it is left empty.
function CompanyField({ company, error, optional }: { company?: CompanyRef; error?: string; optional?: boolean }) {  const id = useId()
  const queryClient = useQueryClient()
  const companies = useCompanies()
  const [picked, setPicked] = useState(company)
  const [text, setText] = useState(company?.name ?? '')
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(0)

  const create = useMutation({
    mutationFn: async (name: string) => {
      const { data, error } = await api.POST('/companies', { body: { name } })
      if (error) throw new ProblemError(error)
      return data
    },
    onSuccess: (created) => {
      pick({ id: created.id, name: created.name })
      return queryClient.invalidateQueries({ queryKey: ['companies'] })
    },
  })

  const options = companyOptions(companies.data ?? [], text)
  const activeIndex = Math.max(0, Math.min(active, options.length - 1))
  const optionId = (i: number) => `${id}-option-${i}`

  // Keep the highlighted option visible in a long list
  useEffect(() => {
    if (open) {
      document.getElementById(`${id}-option-${activeIndex}`)?.scrollIntoView({ block: 'nearest' })
    }
  }, [id, open, activeIndex])

  function pick(c: CompanyRef) {
    setPicked(c)
    setText(c.name)
    setOpen(false)
  }

  function choose(option: Option) {
    if ('company' in option) {
      pick(option.company)
    } else {
      setOpen(false)
      create.mutate(option.newName)
    }
  }

  // Opening starts at the picked company, so the list shows where you are
  function openList() {
    if (open) return
    const pickedIndex = options.findIndex((o) => 'company' in o && o.company.id === picked?.id)
    setOpen(true)
    setActive(Math.max(0, pickedIndex))
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    switch (event.key) {
      case 'ArrowDown':
        event.preventDefault()
        if (open) {
          setActive(Math.min(activeIndex + 1, options.length - 1))
        } else {
          openList()
        }
        break
      case 'ArrowUp':
        event.preventDefault()
        setActive(Math.max(activeIndex - 1, 0))
        break
      case 'Enter':
        // Pick the highlighted option instead of submitting the form
        if (open && options[activeIndex]) {
          event.preventDefault()
          choose(options[activeIndex])
        }
        break
      case 'Escape':
        setOpen(false)
        break
    }
  }

  // Leaving the field without picking shows the picked company again, unless an optional field is left empty
  function handleBlur() {
    setOpen(false)
    if (optional && text.trim() === '') {
      setPicked(undefined)
    } else {
      setText(picked?.name ?? '')
    }
  }

  return (
    <div className="flex flex-col gap-1 text-sm">
      <label htmlFor={`${id}-input`}>Company</label>
      <div className="relative">
        <input
          id={`${id}-input`}
          role="combobox"
          aria-expanded={open}
          aria-controls={`${id}-list`}
          aria-autocomplete="list"
          aria-activedescendant={open && options[activeIndex] ? optionId(activeIndex) : undefined}
          autoComplete="off"
          value={text}
          readOnly={create.isPending}
          onChange={(event) => {
            setText(event.target.value)
            setOpen(true)
            setActive(0)
          }}
          // Select the name, so the first keystroke replaces it
          onFocus={(event) => event.target.select()}
          onClick={openList}
          onBlur={handleBlur}
          onKeyDown={handleKeyDown}
          className="w-full rounded border px-2 py-1"
        />
        <input type="hidden" name="company_id" value={picked?.id ?? ''} />
        {open && options.length > 0 && (
          <ul
            id={`${id}-list`}
            role="listbox"
            className="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded border bg-white shadow"
          >
            {options.map((option, i) => (
              <li
                key={'company' in option ? option.company.id : 'new'}
                id={optionId(i)}
                role="option"
                aria-selected={i === activeIndex}
                // Keep the focus in the input, so blur does not close the list first
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => choose(option)}
                onMouseEnter={() => setActive(i)}
                className={`cursor-pointer px-2 py-1 ${i === activeIndex ? 'bg-gray-100' : ''} ${
                  'company' in option && option.company.id === picked?.id ? 'font-semibold' : ''
                }`}
              >
                {'company' in option ? option.company.name : `Add new company "${option.newName}"`}
              </li>
            ))}
          </ul>
        )}
      </div>
      {companies.error && <span className="text-red-600">Could not load companies: {companies.error.message}</span>}
      {create.error && <span className="text-red-600">Could not add the company: {create.error.message}</span>}
      {error && <span className="text-red-600">{error}</span>}
    </div>
  )
}

export default CompanyField
