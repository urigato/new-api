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
import { describe, expect, it } from 'vitest'

import {
  formatProfileFieldValue,
  parseProfileFieldDefinitions,
  profileFieldDefinitionsSchema,
  profileFieldFilterParam,
  type ProfileFieldDefinition,
} from '../profile-fields'

const t = ((key: string) => key) as unknown as TFunction

function textDef(key: string): ProfileFieldDefinition {
  return {
    key,
    label: 'x',
    type: 'text',
    user_editable: false,
    show_in_list: false,
  }
}

describe('profileFieldDefinitionsSchema', () => {
  it('accepts a valid definition list', () => {
    const defs = [
      {
        key: 'state',
        label: 'State',
        type: 'select',
        options: [{ value: 'A', label: 'a' }],
        user_editable: false,
        show_in_list: true,
      },
    ]
    expect(profileFieldDefinitionsSchema.safeParse(defs).success).toBe(true)
  })

  it.each([
    ['uppercase key', [{ ...textDef('State') }]],
    ['33-char key', [{ ...textDef('a'.repeat(33)) }]],
    ['empty label', [{ ...textDef('a'), label: '' }]],
    ['65-char label', [{ ...textDef('a'), label: 'x'.repeat(65) }]],
    ['select without options', [{ ...textDef('a'), type: 'select' }]],
    ['duplicate key', [textDef('a'), textDef('a')]],
    [
      'duplicate option value',
      [
        {
          ...textDef('a'),
          type: 'select',
          options: [
            { value: 'v', label: '1' },
            { value: 'v', label: '2' },
          ],
        },
      ],
    ],
    ['21 definitions', Array.from({ length: 21 }, (_, i) => textDef(`k${i}`))],
    [
      '51 options',
      [
        {
          ...textDef('a'),
          type: 'select',
          options: Array.from({ length: 51 }, (_, i) => ({
            value: `v${i}`,
            label: `l${i}`,
          })),
        },
      ],
    ],
  ])('rejects %s', (_name, defs) => {
    expect(profileFieldDefinitionsSchema.safeParse(defs).success).toBe(false)
  })

  it('accepts 20 definitions and 50 options', () => {
    const defs = Array.from({ length: 20 }, (_, i) => textDef(`k${i}`))
    expect(profileFieldDefinitionsSchema.safeParse(defs).success).toBe(true)
    const select = [
      {
        ...textDef('a'),
        type: 'select',
        options: Array.from({ length: 50 }, (_, i) => ({
          value: `v${i}`,
          label: `l${i}`,
        })),
      },
    ]
    expect(profileFieldDefinitionsSchema.safeParse(select).success).toBe(true)
  })
})

describe('parseProfileFieldDefinitions', () => {
  it.each([[undefined], [''], ['{'], ['{"a":1}']])(
    'returns an empty list for %s',
    (raw) => {
      expect(parseProfileFieldDefinitions(raw)).toEqual([])
    }
  )

  it('parses a stored definition list', () => {
    const raw = JSON.stringify([textDef('a')])
    expect(parseProfileFieldDefinitions(raw)).toEqual([textDef('a')])
  })
})

describe('formatProfileFieldValue', () => {
  const boolDef = { ...textDef('b'), type: 'boolean' as const }
  const selectDef = {
    ...textDef('s'),
    type: 'select' as const,
    options: [{ value: 'ATTENDING', label: 'Attending' }],
  }

  it('maps boolean values to Yes and No', () => {
    expect(formatProfileFieldValue(boolDef, 'true', t)).toBe('Yes')
    expect(formatProfileFieldValue(boolDef, 'false', t)).toBe('No')
  })

  it('maps a select value to its label and keeps unknown codes', () => {
    expect(formatProfileFieldValue(selectDef, 'ATTENDING', t)).toBe('Attending')
    expect(formatProfileFieldValue(selectDef, 'X9', t)).toBe('X9')
  })

  it('returns a dash when the value is missing', () => {
    expect(formatProfileFieldValue(selectDef, undefined, t)).toBe('-')
    expect(formatProfileFieldValue(boolDef, '', t)).toBe('-')
  })

  it('returns text values as they are', () => {
    expect(formatProfileFieldValue(textDef('a'), 'SW', t)).toBe('SW')
  })
})

describe('profileFieldFilterParam', () => {
  it('prefixes the key with pf_', () => {
    expect(profileFieldFilterParam('state')).toBe('pf_state')
  })
})
