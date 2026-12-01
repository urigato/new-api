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
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ClipboardList } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ProfileFieldInput } from '@/components/profile-field-input'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { TitledCard } from '@/components/ui/titled-card'
import { useProfileFields } from '@/hooks/use-profile-fields'
import { handleServerError } from '@/lib/handle-server-error'
import {
  formatProfileFieldValue,
  updateSelfProfileFields,
  type ProfileFieldValues,
} from '@/lib/profile-fields'
import { createServerError } from '@/lib/server-error-message'

export function ProfileFieldsCard() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { definitions, values } = useProfileFields()
  const [draft, setDraft] = useState<ProfileFieldValues>(values)

  useEffect(() => {
    setDraft(values)
  }, [values])

  const editable = definitions.filter((def) => def.user_editable)
  const changed: ProfileFieldValues = {}
  for (const def of editable) {
    const next = draft[def.key] ?? ''
    if (next !== (values[def.key] ?? '')) changed[def.key] = next
  }
  const hasChanges = Object.keys(changed).length > 0

  const save = useMutation({
    mutationFn: async (payload: ProfileFieldValues) => {
      const response = await updateSelfProfileFields(payload)
      if (!response.success) {
        throw createServerError(response, t('Failed to update settings'))
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: ['profile-fields', 'self'],
      })
      toast.success(t('Saved successfully'))
    },
    onError: (error) =>
      handleServerError(error, t('Failed to update settings')),
  })

  if (definitions.length === 0) return null

  return (
    <TitledCard
      title={t('Additional Information')}
      icon={<ClipboardList className='h-4 w-4' />}
      iconTone='chart-2'
      disableHoverEffect
    >
      <div className='flex flex-col gap-4'>
        {definitions.map((def) => {
          const inputId = `profile-field-${def.key}`
          if (!def.user_editable) {
            return (
              <div key={def.key} className='flex flex-col gap-1'>
                <div className='text-sm font-medium'>{def.label}</div>
                <p className='text-muted-foreground text-sm'>
                  {formatProfileFieldValue(def, values[def.key], t)}
                </p>
              </div>
            )
          }
          return (
            <div key={def.key} className='flex flex-col gap-1.5'>
              <Label htmlFor={inputId}>{def.label}</Label>
              <ProfileFieldInput
                id={inputId}
                definition={def}
                value={draft[def.key] ?? ''}
                disabled={save.isPending}
                onChange={(value) =>
                  setDraft((prev) => ({ ...prev, [def.key]: value }))
                }
              />
            </div>
          )
        })}
        {editable.length > 0 && (
          <div className='flex justify-end border-t pt-4'>
            <Button
              onClick={() => save.mutate(changed)}
              disabled={!hasChanges || save.isPending}
            >
              {save.isPending ? t('Saving...') : t('Save Changes')}
            </Button>
          </div>
        )}
      </div>
    </TitledCard>
  )
}
