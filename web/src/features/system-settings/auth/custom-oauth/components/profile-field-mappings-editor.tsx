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
import { Plus, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useProfileFields } from '@/hooks/use-profile-fields'

import {
  parseProfileFieldMappings,
  stringifyProfileFieldMappings,
  type ProfileFieldMappingRow,
} from './profile-field-mappings'

type ProfileFieldMappingsEditorProps = {
  value: string
  onChange: (value: string) => void
}

export function ProfileFieldMappingsEditor(
  props: ProfileFieldMappingsEditorProps
) {
  const { t } = useTranslation()
  const profileFields = useProfileFields()
  const definitions = profileFields.definitions

  const rows = parseProfileFieldMappings(props.value)

  // Mappings that outlived every definition stay visible so they can be removed;
  // the server rejects a provider whose mapping names an undefined field.
  if (definitions.length === 0 && rows.length === 0) {
    return (
      <p className='text-muted-foreground text-sm'>
        {t('Define profile fields first to map userinfo values.')}
      </p>
    )
  }

  const usedKeys = new Set(rows.map((row) => row.field_key))
  const freeDefinition = definitions.find((def) => !usedKeys.has(def.key))
  const syncItems = [
    { value: 'always', label: t('Every login') },
    { value: 'once', label: t('First login only') },
  ]

  const emit = (next: ProfileFieldMappingRow[]) =>
    props.onChange(stringifyProfileFieldMappings(next))

  const updateRow = (index: number, patch: Partial<ProfileFieldMappingRow>) =>
    emit(rows.map((row, i) => (i === index ? { ...row, ...patch } : row)))

  const addRow = () => {
    if (!freeDefinition) return
    // A user-editable field cannot be overwritten on every login.
    const sync = freeDefinition.user_editable ? 'once' : 'always'
    emit([...rows, { field_key: freeDefinition.key, path: '', sync }])
  }

  return (
    <div className='space-y-3'>
      {rows.map((row, index) => {
        const definition = definitions.find((def) => def.key === row.field_key)
        // A mapping may outlive its definition; keep showing the raw key.
        const fieldItems = definition
          ? definitions.map((def) => ({ value: def.key, label: def.label }))
          : [
              ...definitions.map((def) => ({
                value: def.key,
                label: def.label,
              })),
              { value: row.field_key, label: row.field_key },
            ]

        return (
          <div
            key={row.field_key}
            className='grid gap-2 sm:grid-cols-[1fr_1fr_1fr_auto]'
          >
            <Select
              items={fieldItems}
              value={row.field_key}
              onValueChange={(next) => {
                if (next === null) return
                const target = definitions.find((def) => def.key === next)
                const patch: Partial<ProfileFieldMappingRow> = {
                  field_key: next,
                }
                if (target?.user_editable) patch.sync = 'once'
                updateRow(index, patch)
              }}
            >
              <SelectTrigger className='w-full' aria-label={t('Profile field')}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent alignItemWithTrigger={false}>
                <SelectGroup>
                  {fieldItems.map((item) => (
                    <SelectItem
                      key={item.value}
                      value={item.value}
                      disabled={
                        item.value !== row.field_key && usedKeys.has(item.value)
                      }
                    >
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>

            <Input
              aria-label={t('Userinfo path')}
              placeholder={t('e.g. profile.department')}
              value={row.path}
              onChange={(e) => updateRow(index, { path: e.target.value })}
            />

            <Select
              items={syncItems}
              value={row.sync}
              onValueChange={(next) => {
                if (next === 'always' || next === 'once') {
                  updateRow(index, { sync: next })
                }
              }}
            >
              <SelectTrigger className='w-full' aria-label={t('Sync mode')}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent alignItemWithTrigger={false}>
                <SelectGroup>
                  {syncItems.map((item) => (
                    <SelectItem
                      key={item.value}
                      value={item.value}
                      disabled={
                        item.value === 'always' && !!definition?.user_editable
                      }
                    >
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>

            <Button
              type='button'
              variant='ghost'
              size='icon'
              aria-label={t('Remove mapping')}
              onClick={() => emit(rows.filter((_, i) => i !== index))}
            >
              <Trash2 />
            </Button>
          </div>
        )
      })}

      <Button
        type='button'
        variant='outline'
        size='sm'
        disabled={!freeDefinition}
        onClick={addRow}
      >
        <Plus data-icon='inline-start' />
        {t('Add mapping')}
      </Button>
    </div>
  )
}
