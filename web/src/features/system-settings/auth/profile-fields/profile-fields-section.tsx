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
import { zodResolver } from '@hookform/resolvers/zod'
import { useQueryClient } from '@tanstack/react-query'
import { Plus, Trash2 } from 'lucide-react'
import { useMemo } from 'react'
import { useFieldArray, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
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
  MAX_PROFILE_FIELDS,
  MAX_PROFILE_FIELD_LABEL_LENGTH,
  parseProfileFieldDefinitions,
  profileFieldDefinitionsSchema,
  type ProfileFieldDefinition,
  type ProfileFieldType,
} from '@/lib/profile-fields'

import {
  SettingsForm,
  SettingsSwitchField,
} from '../../components/settings-form-layout'
import { SettingsPageFormActions } from '../../components/settings-page-context'
import { SettingsSection } from '../../components/settings-section'
import { useResetForm } from '../../hooks/use-reset-form'
import { useUpdateOption } from '../../hooks/use-update-option'
import {
  ProfileFieldOptionsEditor,
  type ProfileFieldsFormValues,
} from './profile-field-options-editor'

const OPTION_KEY = 'ProfileFieldDefinitions'

const profileFieldsFormSchema: z.ZodType<
  ProfileFieldsFormValues,
  ProfileFieldsFormValues
> = z.object({
  definitions: profileFieldDefinitionsSchema,
})

const TYPE_ITEMS: { value: ProfileFieldType; labelKey: string }[] = [
  { value: 'text', labelKey: 'Text' },
  { value: 'boolean', labelKey: 'Yes/No' },
  { value: 'select', labelKey: 'Select' },
]

type ProfileFieldsSectionProps = {
  defaultValues: { ProfileFieldDefinitions: string }
}

export function ProfileFieldsSection(props: ProfileFieldsSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const queryClient = useQueryClient()

  const savedDefinitions = useMemo(
    () =>
      parseProfileFieldDefinitions(props.defaultValues.ProfileFieldDefinitions),
    [props.defaultValues.ProfileFieldDefinitions]
  )
  // Keys of rows already on the server are locked: renaming is unsupported.
  const savedKeys = useMemo(
    () => new Set(savedDefinitions.map((def) => def.key)),
    [savedDefinitions]
  )
  const formDefaults = useMemo(
    () => ({ definitions: savedDefinitions }),
    [savedDefinitions]
  )

  const form = useForm<ProfileFieldsFormValues>({
    resolver: zodResolver(profileFieldsFormSchema),
    defaultValues: formDefaults,
  })
  useResetForm(form, formDefaults)

  const rows = useFieldArray({ control: form.control, name: 'definitions' })

  const onSubmit = async (data: ProfileFieldsFormValues) => {
    const definitions = data.definitions.map((def) =>
      def.type === 'select' ? def : { ...def, options: undefined }
    )
    await updateOption.mutateAsync({
      key: OPTION_KEY,
      value: JSON.stringify(definitions),
    })
    // mutateAsync throws on failure, so this runs only after a successful save.
    queryClient.invalidateQueries({ queryKey: ['profile-fields'] })
  }

  const handleTypeChange = (index: number, next: ProfileFieldType) => {
    const options = next === 'select' ? [{ value: '', label: '' }] : undefined
    form.setValue(`definitions.${index}.options`, options)
  }

  const addRow = () => {
    const blank: ProfileFieldDefinition = {
      key: '',
      label: '',
      type: 'text',
      user_editable: false,
      show_in_list: false,
    }
    rows.append(blank)
  }

  const listError = form.formState.errors.definitions

  return (
    <SettingsSection title={t('Profile Fields')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)} autoComplete='off'>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
          />
          <p className='text-muted-foreground text-sm'>
            {t(
              'Define extra user profile fields. Values can be synced from OAuth userinfo and used to filter users.'
            )}
          </p>
          {rows.fields.map((row, index) => (
            <div
              key={row.id}
              className='flex flex-col gap-4 rounded-lg border p-4'
            >
              <div className='grid gap-4 md:grid-cols-3'>
                <FormField
                  control={form.control}
                  name={`definitions.${index}.key`}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Key')}</FormLabel>
                      <FormControl>
                        <Input
                          placeholder='affiliation'
                          maxLength={32}
                          disabled={savedKeys.has(row.key)}
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name={`definitions.${index}.label`}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Display Name')}</FormLabel>
                      <FormControl>
                        <Input
                          maxLength={MAX_PROFILE_FIELD_LABEL_LENGTH}
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name={`definitions.${index}.type`}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Type')}</FormLabel>
                      <Select
                        items={TYPE_ITEMS.map((item) => ({
                          value: item.value,
                          label: t(item.labelKey),
                        }))}
                        value={field.value}
                        onValueChange={(next) => {
                          field.onChange(next)
                          handleTypeChange(index, next as ProfileFieldType)
                        }}
                      >
                        <FormControl>
                          <SelectTrigger className='w-full'>
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent alignItemWithTrigger={false}>
                          <SelectGroup>
                            {TYPE_ITEMS.map((item) => (
                              <SelectItem key={item.value} value={item.value}>
                                {t(item.labelKey)}
                              </SelectItem>
                            ))}
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              {form.watch(`definitions.${index}.type`) === 'select' && (
                <>
                  <ProfileFieldOptionsEditor
                    control={form.control}
                    index={index}
                  />
                  {listError?.[index]?.options?.message && (
                    <p className='text-destructive text-sm'>
                      {t(
                        'Select fields need at least one option, and option values must be unique'
                      )}
                    </p>
                  )}
                </>
              )}

              <div className='flex flex-wrap items-center gap-x-8'>
                <FormField
                  control={form.control}
                  name={`definitions.${index}.user_editable`}
                  render={({ field }) => (
                    <SettingsSwitchField
                      controlId={`profile-field-${index}-editable`}
                      checked={field.value}
                      onCheckedChange={field.onChange}
                      label={t('Editable by user')}
                    />
                  )}
                />
                <FormField
                  control={form.control}
                  name={`definitions.${index}.show_in_list`}
                  render={({ field }) => (
                    <SettingsSwitchField
                      controlId={`profile-field-${index}-show-in-list`}
                      checked={field.value}
                      onCheckedChange={field.onChange}
                      label={t('Show in user list')}
                    />
                  )}
                />
                <Button
                  type='button'
                  variant='ghost'
                  size='sm'
                  className='ml-auto'
                  onClick={() => rows.remove(index)}
                >
                  <Trash2 data-icon='inline-start' />
                  {t('Delete')}
                </Button>
              </div>
            </div>
          ))}

          {(listError?.message || listError?.root?.message) && (
            <p className='text-destructive text-sm'>
              {t('Field keys must be unique')}
            </p>
          )}

          <Button
            type='button'
            variant='outline'
            size='sm'
            className='self-start'
            disabled={rows.fields.length >= MAX_PROFILE_FIELDS}
            onClick={addRow}
          >
            <Plus data-icon='inline-start' />
            {t('Add field')}
          </Button>
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
