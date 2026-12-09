import { useCallback, useState } from 'react'

/**
 * Small form helper: values, per-field errors and a `bind(name)` that returns the props a
 * TextField, SelectField or TextArea needs. Editing a field clears its error.
 */
export function useForm(initial) {
  const [values, setValues] = useState(initial)
  const [errors, setErrors] = useState({})

  const set = useCallback((name, value) => {
    setValues((v) => ({ ...v, [name]: value }))
    setErrors((e) => {
      if (!e[name]) return e
      const { [name]: _removed, ...rest } = e
      return rest
    })
  }, [])

  const bind = (name) => ({
    name,
    value: values[name] ?? '',
    onChange: (e) => set(name, e.target.value),
    error: errors[name],
  })

  return { values, setValues, errors, setErrors, set, bind }
}
