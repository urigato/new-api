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
import { describe, expect, it } from 'vitest'

import { usersSearchSchema } from '../search-schema'

describe('usersSearchSchema profile filters', () => {
  it('keeps a pf_ string array filter next to the known keys', () => {
    const result = usersSearchSchema.parse({
      page: 2,
      pf_state: ['ATTENDING'],
    })

    expect(result).toEqual({ page: 2, pf_state: ['ATTENDING'] })
  })

  it('keeps a pf_ string filter for a text field', () => {
    const result = usersSearchSchema.parse({ pf_affiliation: '소프트' })

    expect(result).toEqual({ pf_affiliation: '소프트' })
  })

  it('drops an unknown key that does not start with pf_', () => {
    const result = usersSearchSchema.parse({ page: 1, other: 'x', pfx: ['a'] })

    expect(result).toEqual({ page: 1 })
  })

  it.each([
    ['a number', 5],
    ['an object', { a: 1 }],
    ['an array holding a number', ['a', 1]],
    ['null', null],
  ])('drops a pf_ value that is %s without throwing', (_name, value) => {
    const result = usersSearchSchema.parse({ page: 3, pf_state: value })

    expect(result).toEqual({ page: 3 })
  })
})
