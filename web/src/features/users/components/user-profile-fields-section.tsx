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

import { SideDrawerSection } from '@/components/drawer-layout'
import { ProfileFieldInput } from '@/components/profile-field-input'
import { Label } from '@/components/ui/label'
import { useProfileFields } from '@/hooks/use-profile-fields'
import type { ProfileFieldValues } from '@/lib/profile-fields'

type UserProfileFieldsSectionProps = {
  userId: number
  values: ProfileFieldValues
  onChange: (values: ProfileFieldValues) => void
}

export function UserProfileFieldsSection(props: UserProfileFieldsSectionProps) {
  const { t } = useTranslation()
  const { definitions } = useProfileFields()

  if (definitions.length === 0) return null

  return (
    <SideDrawerSection>
      <h3 className='text-sm font-medium'>{t('Additional Information')}</h3>
      <div className='flex flex-col gap-3'>
        {definitions.map((definition) => {
          const inputId = `user-${props.userId}-profile-field-${definition.key}`
          return (
            <div key={definition.key} className='flex flex-col gap-1.5'>
              <Label htmlFor={inputId}>{definition.label}</Label>
              <ProfileFieldInput
                id={inputId}
                definition={definition}
                value={props.values[definition.key] ?? ''}
                onChange={(value) =>
                  props.onChange({ ...props.values, [definition.key]: value })
                }
              />
            </div>
          )
        })}
      </div>
    </SideDrawerSection>
  )
}
