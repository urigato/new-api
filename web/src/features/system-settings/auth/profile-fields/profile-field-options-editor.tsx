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
import { useFieldArray, type Control } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormField,
  FormItem,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  MAX_PROFILE_FIELD_OPTIONS,
  type ProfileFieldDefinition,
} from '@/lib/profile-fields'

export type ProfileFieldsFormValues = {
  definitions: ProfileFieldDefinition[]
}

type ProfileFieldOptionsEditorProps = {
  control: Control<ProfileFieldsFormValues>
  index: number
}

export function ProfileFieldOptionsEditor(
  props: ProfileFieldOptionsEditorProps
) {
  const { t } = useTranslation()
  const options = useFieldArray({
    control: props.control,
    name: `definitions.${props.index}.options` as 'definitions.0.options',
  })

  return (
    <div className='flex flex-col gap-2'>
      <p className='text-sm font-medium'>{t('Options')}</p>
      {options.fields.map((option, optionIndex) => (
        <div key={option.id} className='flex items-start gap-2'>
          <FormField
            control={props.control}
            name={`definitions.${props.index}.options.${optionIndex}.value`}
            render={({ field }) => (
              <FormItem className='flex-1'>
                <FormControl>
                  <Input
                    placeholder={t('Value')}
                    aria-label={t('Option value')}
                    maxLength={255}
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={props.control}
            name={`definitions.${props.index}.options.${optionIndex}.label`}
            render={({ field }) => (
              <FormItem className='flex-1'>
                <FormControl>
                  <Input
                    placeholder={t('Label')}
                    aria-label={t('Option label')}
                    maxLength={64}
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <Button
            type='button'
            variant='ghost'
            size='icon'
            aria-label={t('Remove option')}
            onClick={() => options.remove(optionIndex)}
          >
            <Trash2 />
          </Button>
        </div>
      ))}
      <Button
        type='button'
        variant='outline'
        size='sm'
        className='self-start'
        disabled={options.fields.length >= MAX_PROFILE_FIELD_OPTIONS}
        onClick={() => options.append({ value: '', label: '' })}
      >
        <Plus data-icon='inline-start' />
        {t('Add option')}
      </Button>
    </div>
  )
}
