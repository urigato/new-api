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
import { renderHook } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { useTableUrlState } from '../use-table-url-state'

type FilterConfig = { columnId: string; searchKey: string; type: 'array' }

const statusConfig: FilterConfig = {
  columnId: 'status',
  searchKey: 'status',
  type: 'array',
}
const stateConfig: FilterConfig = {
  columnId: 'pf_state',
  searchKey: 'pf_state',
  type: 'array',
}
const search = { status: ['1'], pf_state: ['LEAVE'] }

it('reads a URL filter whose config is added after the first render', () => {
  const navigate = vi.fn()
  const { result, rerender } = renderHook(
    (props: { configs: FilterConfig[] }) =>
      useTableUrlState({ search, navigate, columnFilters: props.configs }),
    { initialProps: { configs: [statusConfig] } }
  )
  expect(result.current.columnFilters).toEqual([{ id: 'status', value: ['1'] }])

  rerender({ configs: [statusConfig, stateConfig] })

  expect(result.current.columnFilters).toEqual([
    { id: 'status', value: ['1'] },
    { id: 'pf_state', value: ['LEAVE'] },
  ])
  expect(navigate).not.toHaveBeenCalled()
})
