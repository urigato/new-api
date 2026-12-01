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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { toast } from 'sonner'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'
import type { ProfileFieldDefinition } from '@/lib/profile-fields'
import { useAuthStore } from '@/stores/auth-store'

import type { User } from '../../types'
import { UsersMutateDrawer } from '../users-mutate-drawer'
import { UsersProvider } from '../users-provider'

const target: User = {
  id: 2,
  username: 'student',
  display_name: 'Student',
  role: 1,
  status: 1,
  quota: 0,
  used_quota: 0,
  request_count: 0,
  group: 'default',
}

const definitions: ProfileFieldDefinition[] = [
  {
    key: 'affiliation',
    label: 'Affiliation',
    type: 'text',
    user_editable: false,
    show_in_list: true,
  },
  {
    key: 'state',
    label: 'Academic state',
    type: 'select',
    options: [{ value: 'ATTENDING', label: 'Attending' }],
    user_editable: false,
    show_in_list: true,
  },
]

const PROFILE_URL = '/api/user/2/profile-fields'

function renderDrawer(defs: ProfileFieldDefinition[]) {
  useAuthStore
    .getState()
    .auth.setUser({ id: 1, username: 'operator', role: 100 })
  const get = vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url === '/api/user/self/profile-fields') {
      return {
        data: { success: true, data: { definitions: defs, values: {} } },
      }
    }
    if (url === PROFILE_URL) {
      return {
        data: {
          success: true,
          data: {
            definitions: defs,
            values: { affiliation: 'Software', state: 'ATTENDING' },
          },
        },
      }
    }
    if (url === '/api/authz/catalog') {
      return { data: { success: true, data: { resources: [], roles: [] } } }
    }
    if (url === '/api/group/') {
      return { data: { success: true, data: ['default'] } }
    }
    return { data: { success: true, data: target } }
  })
  const onOpenChange = vi.fn()
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <UsersProvider>
        <UsersMutateDrawer
          open
          onOpenChange={onOpenChange}
          currentRow={target}
        />
      </UsersProvider>
    </QueryClientProvider>
  )
  return { get, onOpenChange }
}

function mockPut(profileResult: { success: boolean; message?: string }) {
  return vi.spyOn(api, 'put').mockImplementation(async (url) => {
    if (url === PROFILE_URL) return { data: profileResult }
    return { data: { success: true } }
  })
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  useAuthStore.getState().auth.reset()
})

describe('user drawer profile fields', () => {
  it('without definitions renders no section and requests no profile values', async () => {
    const put = mockPut({ success: true })
    const { get, onOpenChange } = renderDrawer([])
    await screen.findByDisplayValue('Student')

    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }))

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false))
    expect(screen.queryByText('Additional Information')).toBeNull()
    expect(get).not.toHaveBeenCalledWith(PROFILE_URL)
    expect(put).toHaveBeenCalledTimes(1)
  })

  it('loads the target user values into the section', async () => {
    mockPut({ success: true })
    renderDrawer(definitions)

    expect(await screen.findByLabelText('Affiliation')).toHaveValue('Software')
    expect(screen.getByText('Additional Information')).toBeVisible()
  })

  it('sends only changed keys after the user update succeeds', async () => {
    const put = mockPut({ success: true })
    const { onOpenChange } = renderDrawer(definitions)
    const input = await screen.findByLabelText('Affiliation')
    await screen.findByDisplayValue('Student')

    await userEvent.clear(input)
    await userEvent.type(input, 'AI')
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }))

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false))
    expect(put.mock.calls.map((call) => call[0])).toEqual([
      '/api/user/',
      PROFILE_URL,
    ])
    expect(put).toHaveBeenLastCalledWith(PROFILE_URL, {
      values: { affiliation: 'AI' },
    })
  })

  it('skips the profile update when no value changed', async () => {
    const put = mockPut({ success: true })
    const { onOpenChange } = renderDrawer(definitions)
    await screen.findByLabelText('Affiliation')
    await screen.findByDisplayValue('Student')

    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }))

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false))
    expect(put).not.toHaveBeenCalledWith(PROFILE_URL, expect.anything())
  })

  it('keeps the drawer open and shows the server message when the profile update fails', async () => {
    mockPut({ success: false, message: 'Profile field is not editable' })
    const toastError = vi.spyOn(toast, 'error')
    const { onOpenChange } = renderDrawer(definitions)
    const input = await screen.findByLabelText('Affiliation')
    await screen.findByDisplayValue('Student')

    await userEvent.type(input, 'X')
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }))

    await waitFor(() =>
      expect(toastError).toHaveBeenCalledWith('Profile field is not editable')
    )
    expect(onOpenChange).not.toHaveBeenCalledWith(false)
  })
})
