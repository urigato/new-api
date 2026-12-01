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
import type { TFunction } from 'i18next'
import * as z from 'zod'

import { api } from '@/lib/api'

export type ProfileFieldType = 'text' | 'boolean' | 'select'

export interface ProfileFieldOption {
  value: string
  label: string
}

export interface ProfileFieldDefinition {
  key: string
  label: string
  type: ProfileFieldType
  options?: ProfileFieldOption[]
  user_editable: boolean
  show_in_list: boolean
}

export type ProfileFieldValues = Record<string, string>

export interface ProfileFieldsPayload {
  definitions: ProfileFieldDefinition[]
  values: ProfileFieldValues
}

interface ApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export const PROFILE_FIELD_KEY_PATTERN = /^[a-z][a-z0-9_]{0,31}$/
export const MAX_PROFILE_FIELDS = 20
export const MAX_PROFILE_FIELD_OPTIONS = 50
export const MAX_PROFILE_FIELD_LABEL_LENGTH = 64
export const MAX_PROFILE_FIELD_VALUE_LENGTH = 255

// Lengths are counted in code points to match the backend's rune counting.
function codePointLength(value: string): number {
  return [...value].length
}

function hasUniqueValues(values: string[]): boolean {
  return new Set(values).size === values.length
}

const optionSchema = z.object({
  value: z
    .string()
    .min(1)
    .refine((v) => codePointLength(v) <= MAX_PROFILE_FIELD_VALUE_LENGTH),
  label: z
    .string()
    .min(1)
    .refine((v) => codePointLength(v) <= MAX_PROFILE_FIELD_LABEL_LENGTH),
})

const definitionSchema = z
  .object({
    key: z.string().regex(PROFILE_FIELD_KEY_PATTERN),
    label: z
      .string()
      .min(1)
      .refine((v) => codePointLength(v) <= MAX_PROFILE_FIELD_LABEL_LENGTH),
    type: z.enum(['text', 'boolean', 'select']),
    options: z.array(optionSchema).max(MAX_PROFILE_FIELD_OPTIONS).optional(),
    user_editable: z.boolean(),
    show_in_list: z.boolean(),
  })
  .superRefine((def, ctx) => {
    const options = def.options ?? []
    if (def.type === 'select' && options.length === 0) {
      ctx.addIssue({ code: 'custom', path: ['options'], message: 'required' })
    }
    if (def.type !== 'select' && options.length > 0) {
      ctx.addIssue({ code: 'custom', path: ['options'], message: 'unused' })
    }
    if (!hasUniqueValues(options.map((o) => o.value))) {
      ctx.addIssue({ code: 'custom', path: ['options'], message: 'duplicate' })
    }
  })

export const profileFieldDefinitionsSchema: z.ZodType<
  ProfileFieldDefinition[],
  ProfileFieldDefinition[]
> = z
  .array(definitionSchema)
  .max(MAX_PROFILE_FIELDS)
  .refine((defs) => hasUniqueValues(defs.map((d) => d.key)), {
    message: 'duplicate key',
  })

export function parseProfileFieldDefinitions(
  raw: string | undefined
): ProfileFieldDefinition[] {
  if (!raw) return []
  try {
    const parsed = profileFieldDefinitionsSchema.safeParse(JSON.parse(raw))
    return parsed.success ? parsed.data : []
  } catch {
    return []
  }
}

export function formatProfileFieldValue(
  def: ProfileFieldDefinition,
  value: string | undefined,
  t: TFunction
): string {
  if (!value) return '-'
  if (def.type === 'boolean') {
    return value === 'true' ? t('Yes') : t('No')
  }
  if (def.type === 'select') {
    return def.options?.find((o) => o.value === value)?.label ?? value
  }
  return value
}

export function profileFieldFilterParam(key: string): string {
  return `pf_${key}`
}

export async function getSelfProfileFields(): Promise<
  ApiResponse<ProfileFieldsPayload>
> {
  const res = await api.get('/api/user/self/profile-fields')
  return res.data
}

export async function updateSelfProfileFields(
  values: ProfileFieldValues
): Promise<ApiResponse<ProfileFieldsPayload>> {
  const res = await api.put('/api/user/self/profile-fields', { values })
  return res.data
}

export async function getUserProfileFields(
  userId: number
): Promise<ApiResponse<ProfileFieldsPayload>> {
  const res = await api.get(`/api/user/${userId}/profile-fields`)
  return res.data
}

export async function updateUserProfileFields(
  userId: number,
  values: ProfileFieldValues
): Promise<ApiResponse<ProfileFieldsPayload>> {
  const res = await api.put(`/api/user/${userId}/profile-fields`, { values })
  return res.data
}
