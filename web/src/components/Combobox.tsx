import { Fragment, useEffect, useId, useState } from 'react'
import type { KeyboardEvent, ReactNode } from 'react'

type Id = number | string

export type Item<T extends Id = number> = { id: T; name: string }

// Option is an item to pick. Options with the same group must follow each other.
export type Option<T extends Id = number> = { item: Item<T>; group?: string; detail?: ReactNode }

type Props<T extends Id> = {
  label: string
  // The form field that submits the picked item's id, empty until one is picked
  name: string
  options: Option<T>[]
  picked?: Item<T>
  onPick: (item?: Item<T>) => void
  // Leaving an optional field empty clears the picked item
  optional?: boolean
  // Offers to add the typed name when no item has it
  add?: { label: string; onAdd: (name: string) => void; isPending: boolean }
  // Error messages
  children?: ReactNode
}

// Combobox is a text field that searches the options while typing.
function Combobox<T extends Id>({ label, name, options, picked, onPick, optional, add, children }: Props<T>) {
  const id = useId()
  // What is being typed, undefined while the field shows the picked item
  const [text, setText] = useState<string>()
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(0)

  const query = (text ?? '').trim()
  const matches = options.filter((o) => o.item.name.toLowerCase().includes(query.toLowerCase()))
  const canAdd = add && query && !matches.some((o) => o.item.name.toLowerCase() === query.toLowerCase())
  const count = matches.length + (canAdd ? 1 : 0)
  // -1 when nothing is highlighted
  const activeIndex = Math.min(active, count - 1)
  const optionId = (i: number) => `${id}-option-${i}`

  // Keep the highlighted option visible in a long list
  useEffect(() => {
    if (open) {
      document.getElementById(`${id}-option-${activeIndex}`)?.scrollIntoView({ block: 'nearest' })
    }
  }, [id, open, activeIndex])

  function choose(i: number) {
    setOpen(false)
    if (i < matches.length) {
      onPick(matches[i].item)
      setText(undefined)
    } else {
      // Keep the typed name visible while it is being added
      add?.onAdd(query)
    }
  }

  // Opening starts at the picked item, so the list shows where you are
  function openList() {
    if (open) return
    const pickedIndex = matches.findIndex((o) => o.item.id === picked?.id)
    setOpen(true)
    setActive(Math.max(0, pickedIndex))
  }

  function handleChange(value: string) {
    const cleared = optional && value.trim() === ''
    if (cleared) onPick(undefined)
    setText(value)
    setOpen(true)
    // Enter in a cleared field must not pick the first option
    setActive(cleared ? -1 : 0)
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    switch (event.key) {
      case 'ArrowDown':
        event.preventDefault()
        if (open) {
          setActive(Math.min(activeIndex + 1, count - 1))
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
        if (open && activeIndex >= 0) {
          event.preventDefault()
          choose(activeIndex)
        }
        break
      case 'Escape':
        setOpen(false)
        break
    }
  }

  // Leaving the field without picking shows the picked item again
  function handleBlur() {
    setOpen(false)
    setText(undefined)
  }

  function optionProps(i: number) {
    return {
      id: optionId(i),
      role: 'option',
      'aria-selected': i === activeIndex,
      onClick: () => choose(i),
      onMouseEnter: () => setActive(i),
    }
  }

  const optionClass = (i: number) => `cursor-pointer px-2 py-1 ${i === activeIndex ? 'bg-gray-100' : ''}`

  return (
    <div className="flex flex-col gap-1 text-sm">
      <label htmlFor={`${id}-input`}>{label}</label>
      <div className="relative">
        <input
          id={`${id}-input`}
          role="combobox"
          aria-expanded={open}
          aria-controls={`${id}-list`}
          aria-autocomplete="list"
          aria-activedescendant={open && activeIndex >= 0 ? optionId(activeIndex) : undefined}
          autoComplete="off"
          value={text ?? picked?.name ?? ''}
          readOnly={add?.isPending}
          onChange={(event) => handleChange(event.target.value)}
          // Select the name, so the first keystroke replaces it
          onFocus={(event) => event.target.select()}
          onClick={openList}
          onBlur={handleBlur}
          onKeyDown={handleKeyDown}
          className="w-full rounded border px-2 py-1"
        />
        <input type="hidden" name={name} value={picked?.id ?? ''} />
        {open && count > 0 && (
          <ul
            id={`${id}-list`}
            role="listbox"
            // Keep the focus in the input, so blur does not close the list first
            onMouseDown={(event) => event.preventDefault()}
            className="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded border bg-white shadow"
          >
            {matches.map(({ item, group, detail }, i) => (
              <Fragment key={item.id}>
                {group && group !== matches[i - 1]?.group && (
                  <li role="presentation" className="px-2 pt-2 pb-1 text-xs text-gray-500">
                    {group}
                  </li>
                )}
                <li
                  {...optionProps(i)}
                  className={`${optionClass(i)} ${item.id === picked?.id ? 'font-semibold' : ''}`}
                >
                  {item.name}
                  {detail}
                </li>
              </Fragment>
            ))}
            {canAdd && (
              <li {...optionProps(matches.length)} className={optionClass(matches.length)}>
                {add.label} "{query}"
              </li>
            )}
          </ul>
        )}
      </div>
      {children}
    </div>
  )
}

export default Combobox
