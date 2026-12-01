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
import type { ColumnFiltersState, OnChangeFn } from '@tanstack/react-table'

import { useDebouncedColumnFilter } from '@/components/data-table'
import { Input } from '@/components/ui/input'
import {
  profileFieldFilterParam,
  type ProfileFieldDefinition,
} from '@/lib/profile-fields'

type ProfileFieldTextFilterProps = {
  definition: ProfileFieldDefinition
  columnFilters: ColumnFiltersState
  onColumnFiltersChange: OnChangeFn<ColumnFiltersState>
}

export function ProfileFieldTextFilter(props: ProfileFieldTextFilterProps) {
  const filter = useDebouncedColumnFilter({
    columnFilters: props.columnFilters,
    columnId: profileFieldFilterParam(props.definition.key),
    onColumnFiltersChange: props.onColumnFiltersChange,
    delay: 500,
  })

  return (
    <Input
      aria-label={props.definition.label}
      placeholder={props.definition.label}
      value={filter.inputValue}
      onChange={filter.onChange}
      onCompositionStart={filter.onCompositionStart}
      onCompositionEnd={filter.onCompositionEnd}
      className='w-full sm:w-[150px] lg:w-[180px]'
    />
  )
}
