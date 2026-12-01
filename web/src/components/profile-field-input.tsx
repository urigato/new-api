/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { useTranslation } from 'react-i18next'

import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  MAX_PROFILE_FIELD_VALUE_LENGTH,
  type ProfileFieldDefinition,
  type ProfileFieldOption,
} from '@/lib/profile-fields'

// Select items cannot carry an empty value, so "not set" uses a sentinel.
const UNSET_VALUE = '__unset__'

type ProfileFieldInputProps = {
  definition: ProfileFieldDefinition
  value: string
  onChange: (value: string) => void
  disabled?: boolean
  id?: string
}

export function ProfileFieldInput(props: ProfileFieldInputProps) {
  const { t } = useTranslation()

  if (props.definition.type === 'text') {
    return (
      <Input
        id={props.id}
        value={props.value}
        maxLength={MAX_PROFILE_FIELD_VALUE_LENGTH}
        disabled={props.disabled}
        onChange={(e) => props.onChange(e.target.value)}
      />
    )
  }

  const options: ProfileFieldOption[] =
    props.definition.type === 'boolean'
      ? [
          { value: 'true', label: t('Yes') },
          { value: 'false', label: t('No') },
        ]
      : [...(props.definition.options ?? [])]

  // Show an out-of-definition value (e.g. a raw code synced from OAuth) as-is.
  if (props.value && !options.some((o) => o.value === props.value)) {
    options.push({ value: props.value, label: props.value })
  }

  const items = [{ value: UNSET_VALUE, label: t('Not set') }, ...options]

  return (
    <Select
      items={items}
      value={props.value || UNSET_VALUE}
      disabled={props.disabled}
      onValueChange={(next) =>
        props.onChange(next === UNSET_VALUE || next === null ? '' : next)
      }
    >
      <SelectTrigger id={props.id} className='w-full'>
        <SelectValue />
      </SelectTrigger>
      <SelectContent alignItemWithTrigger={false}>
        <SelectGroup>
          {items.map((item) => (
            <SelectItem key={item.value} value={item.value}>
              {item.label}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
    </Select>
  )
}
