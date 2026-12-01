import {
  flexRender,
  getCoreRowModel,
  useReactTable,
  type ColumnDef,
} from '@tanstack/react-table'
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
import { cleanup, render, screen } from '@testing-library/react'
import type { TFunction } from 'i18next'
import { afterEach, describe, expect, it } from 'vitest'

import type { ProfileFieldDefinition } from '@/lib/profile-fields'

import type { User } from '../../types'
import {
  buildProfileFieldColumns,
  buildProfileFieldFilterDefs,
  buildProfileFieldUrlFilters,
  collectProfileFilters,
} from '../profile-field-columns'

const t = ((key: string) => key) as unknown as TFunction

const definitions: ProfileFieldDefinition[] = [
  {
    key: 'affiliation',
    label: '소속',
    type: 'text',
    user_editable: false,
    show_in_list: true,
  },
  {
    key: 'state',
    label: '학적 상태',
    type: 'select',
    options: [
      { value: 'ATTENDING', label: '재학' },
      { value: 'LEAVE', label: '휴학' },
    ],
    user_editable: false,
    show_in_list: true,
  },
  {
    key: 'is_faculty',
    label: '교직원 여부',
    type: 'boolean',
    user_editable: false,
    show_in_list: true,
  },
  {
    key: 'memo',
    label: '메모',
    type: 'text',
    user_editable: true,
    show_in_list: false,
  },
]

function makeUser(profileFields?: Record<string, string>): User {
  return {
    id: 1,
    username: 'u1',
    display_name: 'U1',
    quota: 0,
    used_quota: 0,
    request_count: 0,
    group: 'default',
    status: 1,
    role: 1,
    profile_fields: profileFields,
  }
}

function CellProbe(props: {
  columns: ColumnDef<User>[]
  user: User
  columnId: string
}) {
  const table = useReactTable({
    data: [props.user],
    columns: props.columns,
    getCoreRowModel: getCoreRowModel(),
  })
  const cell = table
    .getRowModel()
    .rows[0].getVisibleCells()
    .find((c) => c.column.id === props.columnId)
  if (!cell) return null
  return (
    <div data-testid='cell'>
      {flexRender(cell.column.columnDef.cell, cell.getContext())}
    </div>
  )
}

afterEach(() => {
  cleanup()
})

describe('buildProfileFieldColumns', () => {
  it('returns one column per listed definition in definition order', () => {
    const columns = buildProfileFieldColumns(definitions, t)

    expect(columns.map((c) => c.id)).toEqual([
      'pf_affiliation',
      'pf_state',
      'pf_is_faculty',
    ])
  })

  it.each([
    ['a defined option value', { state: 'ATTENDING' }, '재학'],
    ['a value outside the options', { state: 'X9' }, 'X9'],
    ['a missing value', undefined, '-'],
  ])('renders the select cell for %s', (_name, profileFields, expected) => {
    render(
      <CellProbe
        columns={buildProfileFieldColumns(definitions, t)}
        user={makeUser(profileFields)}
        columnId='pf_state'
      />
    )

    expect(screen.getByTestId('cell')).toHaveTextContent(expected)
  })

  it('renders a boolean cell with the translated yes label', () => {
    render(
      <CellProbe
        columns={buildProfileFieldColumns(definitions, t)}
        user={makeUser({ is_faculty: 'true' })}
        columnId='pf_is_faculty'
      />
    )

    expect(screen.getByTestId('cell')).toHaveTextContent('Yes')
  })
})

describe('buildProfileFieldFilterDefs', () => {
  it('returns dropdown filters only for listed select and boolean definitions', () => {
    const filters = buildProfileFieldFilterDefs(definitions, t)

    expect(filters.map((f) => f.columnId)).toEqual([
      'pf_state',
      'pf_is_faculty',
    ])
    expect(filters[0].title).toBe('학적 상태')
    expect(filters[0].options).toEqual([
      { value: 'ATTENDING', label: '재학' },
      { value: 'LEAVE', label: '휴학' },
    ])
  })

  it('gives a boolean filter exactly the true and false options', () => {
    const booleanFilter = buildProfileFieldFilterDefs(definitions, t).find(
      (f) => f.columnId === 'pf_is_faculty'
    )

    expect(booleanFilter?.options.map((o) => o.value)).toEqual([
      'true',
      'false',
    ])
  })
})

describe('buildProfileFieldUrlFilters', () => {
  it('uses array state for dropdown filters and string state for text filters', () => {
    expect(buildProfileFieldUrlFilters(definitions)).toEqual([
      {
        columnId: 'pf_affiliation',
        searchKey: 'pf_affiliation',
        type: 'string',
      },
      { columnId: 'pf_state', searchKey: 'pf_state', type: 'array' },
      { columnId: 'pf_is_faculty', searchKey: 'pf_is_faculty', type: 'array' },
    ])
  })
})

describe('collectProfileFilters', () => {
  it('maps profile column filters to field keys and ignores other columns', () => {
    const filters = collectProfileFilters(definitions, [
      { id: 'pf_state', value: ['LEAVE'] },
      { id: 'pf_affiliation', value: '소프트' },
      { id: 'status', value: ['1'] },
    ])

    expect(filters).toEqual({ state: 'LEAVE', affiliation: '소프트' })
  })

  it('skips empty filter values', () => {
    const filters = collectProfileFilters(definitions, [
      { id: 'pf_state', value: [] },
      { id: 'pf_affiliation', value: '  ' },
    ])

    expect(filters).toEqual({})
  })
})

describe('with no definitions', () => {
  it('returns empty results from every builder', () => {
    expect(buildProfileFieldColumns([], t)).toEqual([])
    expect(buildProfileFieldFilterDefs([], t)).toEqual([])
    expect(buildProfileFieldUrlFilters([])).toEqual([])
    expect(
      collectProfileFilters([], [{ id: 'pf_state', value: ['LEAVE'] }])
    ).toEqual({})
  })
})
