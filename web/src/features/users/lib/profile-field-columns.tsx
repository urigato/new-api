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
import type { ColumnDef, ColumnFiltersState } from '@tanstack/react-table'
import type { TFunction } from 'i18next'

import type { FilterDef } from '@/components/data-table'
import { LongText } from '@/components/long-text'
import {
  formatProfileFieldValue,
  profileFieldFilterParam,
  type ProfileFieldDefinition,
} from '@/lib/profile-fields'

import type { User } from '../types'

// Columns, filters and URL state all cover only the fields shown in the list.
function listedDefinitions(
  defs: ProfileFieldDefinition[]
): ProfileFieldDefinition[] {
  return defs.filter((def) => def.show_in_list)
}

export function buildProfileFieldColumns(
  defs: ProfileFieldDefinition[],
  t: TFunction
): ColumnDef<User>[] {
  return listedDefinitions(defs).map((def) => ({
    id: profileFieldFilterParam(def.key),
    accessorFn: (user) => user.profile_fields?.[def.key] ?? '',
    header: def.label,
    cell: ({ row }) => (
      <LongText className='max-w-[160px] text-sm'>
        {formatProfileFieldValue(
          def,
          row.original.profile_fields?.[def.key],
          t
        )}
      </LongText>
    ),
    enableSorting: false,
    size: 140,
  }))
}

export function buildProfileFieldFilterDefs(
  defs: ProfileFieldDefinition[],
  t: TFunction
): FilterDef[] {
  const filters: FilterDef[] = []
  for (const def of listedDefinitions(defs)) {
    if (def.type === 'text') continue
    const options =
      def.type === 'boolean'
        ? [
            { value: 'true', label: t('Yes') },
            { value: 'false', label: t('No') },
          ]
        : (def.options ?? []).map((o) => ({ value: o.value, label: o.label }))
    filters.push({
      columnId: profileFieldFilterParam(def.key),
      title: def.label,
      options,
      // The search API matches one value per field.
      singleSelect: true,
    })
  }
  return filters
}

export function buildProfileFieldUrlFilters(
  defs: ProfileFieldDefinition[]
): { columnId: string; searchKey: string; type: 'array' | 'string' }[] {
  return listedDefinitions(defs).map((def) => ({
    columnId: profileFieldFilterParam(def.key),
    searchKey: profileFieldFilterParam(def.key),
    type: def.type === 'text' ? 'string' : 'array',
  }))
}

export function collectProfileFilters(
  defs: ProfileFieldDefinition[],
  columnFilters: ColumnFiltersState
): Record<string, string> {
  const filters: Record<string, string> = {}
  for (const def of listedDefinitions(defs)) {
    const raw = columnFilters.find(
      (filter) => filter.id === profileFieldFilterParam(def.key)
    )?.value
    const value = Array.isArray(raw) ? raw[0] : raw
    if (typeof value === 'string' && value.trim() !== '') {
      filters[def.key] = value
    }
  }
  return filters
}
