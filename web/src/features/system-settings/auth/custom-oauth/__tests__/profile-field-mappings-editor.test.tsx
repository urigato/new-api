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
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import type { ProfileFieldDefinition } from '@/lib/profile-fields'

import {
  parseProfileFieldMappings,
  stringifyProfileFieldMappings,
} from '../components/profile-field-mappings'
import { ProfileFieldMappingsEditor } from '../components/profile-field-mappings-editor'

const mockDefinitions = vi.hoisted(() => ({
  current: [] as ProfileFieldDefinition[],
}))

vi.mock('@/hooks/use-profile-fields', () => ({
  useProfileFields: () => ({
    definitions: mockDefinitions.current,
    values: {},
    isLoading: false,
  }),
}))

const affiliation: ProfileFieldDefinition = {
  key: 'affiliation',
  label: 'Affiliation',
  type: 'text',
  user_editable: false,
  show_in_list: true,
}
const nickname: ProfileFieldDefinition = {
  key: 'nickname',
  label: 'Nickname',
  type: 'text',
  user_editable: true,
  show_in_list: false,
}

beforeEach(() => {
  mockDefinitions.current = [affiliation, nickname]
})

describe('profile field mapping serialization', () => {
  it('returns no rows for an empty or broken value', () => {
    expect(parseProfileFieldMappings('')).toEqual([])
    expect(parseProfileFieldMappings('{broken')).toEqual([])
  })

  it('returns an empty string when there are no rows', () => {
    expect(stringifyProfileFieldMappings([])).toBe('')
  })

  it('keeps rows intact through a parse and stringify round trip', () => {
    const rows = [
      {
        field_key: 'affiliation',
        path: 'profile.dept',
        sync: 'always' as const,
      },
      { field_key: 'nickname', path: 'nick', sync: 'once' as const },
    ]
    expect(
      parseProfileFieldMappings(stringifyProfileFieldMappings(rows))
    ).toEqual(rows)
  })
})

describe('ProfileFieldMappingsEditor', () => {
  it('shows only a hint when no profile field is defined', () => {
    mockDefinitions.current = []
    render(<ProfileFieldMappingsEditor value='' onChange={vi.fn()} />)

    expect(
      screen.getByText('Define profile fields first to map userinfo values.')
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Add mapping' })).toBeNull()
  })

  it('disables the always sync mode for a user-editable field', async () => {
    const user = userEvent.setup()
    const value = stringifyProfileFieldMappings([
      { field_key: 'nickname', path: 'nick', sync: 'once' },
    ])
    render(<ProfileFieldMappingsEditor value={value} onChange={vi.fn()} />)

    await user.click(screen.getByRole('combobox', { name: 'Sync mode' }))

    expect(screen.getByRole('option', { name: 'Every login' })).toHaveAttribute(
      'aria-disabled',
      'true'
    )
    expect(
      screen.getByRole('option', { name: 'First login only' })
    ).not.toHaveAttribute('aria-disabled', 'true')
  })

  it('disables a field already chosen by another row', async () => {
    const user = userEvent.setup()
    const value = stringifyProfileFieldMappings([
      { field_key: 'affiliation', path: 'dept', sync: 'always' },
      { field_key: 'nickname', path: 'nick', sync: 'once' },
    ])
    render(<ProfileFieldMappingsEditor value={value} onChange={vi.fn()} />)

    await user.click(
      screen.getAllByRole('combobox', { name: 'Profile field' })[1]
    )

    expect(screen.getByRole('option', { name: 'Affiliation' })).toHaveAttribute(
      'aria-disabled',
      'true'
    )
    expect(
      screen.getByRole('option', { name: 'Nickname' })
    ).not.toHaveAttribute('aria-disabled', 'true')
  })

  it('adds a row with the first free field and a sync mode that fits it', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    const value = stringifyProfileFieldMappings([
      { field_key: 'affiliation', path: 'dept', sync: 'always' },
    ])
    render(<ProfileFieldMappingsEditor value={value} onChange={onChange} />)

    await user.click(screen.getByRole('button', { name: 'Add mapping' }))

    expect(parseProfileFieldMappings(onChange.mock.calls[0][0])).toEqual([
      { field_key: 'affiliation', path: 'dept', sync: 'always' },
      { field_key: 'nickname', path: '', sync: 'once' },
    ])
  })

  it('emits an empty string after the last row is removed', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    const value = stringifyProfileFieldMappings([
      { field_key: 'affiliation', path: 'dept', sync: 'always' },
    ])
    render(<ProfileFieldMappingsEditor value={value} onChange={onChange} />)

    await user.click(screen.getByRole('button', { name: 'Remove mapping' }))

    expect(onChange).toHaveBeenCalledWith('')
  })

  it('writes an edited userinfo path back into the value', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    const value = stringifyProfileFieldMappings([
      { field_key: 'affiliation', path: 'dep', sync: 'always' },
    ])
    render(<ProfileFieldMappingsEditor value={value} onChange={onChange} />)

    await user.type(screen.getByRole('textbox', { name: 'Userinfo path' }), 't')

    expect(parseProfileFieldMappings(onChange.mock.calls[0][0])).toEqual([
      { field_key: 'affiliation', path: 'dept', sync: 'always' },
    ])
  })
})
