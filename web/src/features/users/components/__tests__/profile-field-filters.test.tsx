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
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { TooltipProvider } from '@/components/ui/tooltip'
import { api } from '@/lib/api'
import type { ProfileFieldDefinition } from '@/lib/profile-fields'
import { useAuthStore } from '@/stores/auth-store'

import { UsersProvider } from '../users-provider'
import { UsersTable } from '../users-table'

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
    options: [
      { value: 'ATTENDING', label: 'Attending' },
      { value: 'LEAVE', label: 'On leave' },
    ],
    user_editable: false,
    show_in_list: true,
  },
]

const listedUser = {
  id: 2,
  username: 'student',
  display_name: 'Student',
  role: 1,
  status: 1,
  quota: 0,
  used_quota: 0,
  request_count: 0,
  group: 'default',
  profile_fields: { affiliation: 'Software', state: 'LEAVE' },
}

const clients: QueryClient[] = []

function UsersPage() {
  return (
    <TooltipProvider>
      <UsersProvider>
        <UsersTable />
      </UsersProvider>
    </TooltipProvider>
  )
}

async function renderUsers(defs: ProfileFieldDefinition[], url = '/users/') {
  useAuthStore.getState().auth.setUser({ id: 1, username: 'admin', role: 100 })
  const get = vi.spyOn(api, 'get').mockImplementation(async (requestUrl) => {
    if (requestUrl === '/api/user/self/profile-fields') {
      return {
        data: { success: true, data: { definitions: defs, values: {} } },
      }
    }
    if (requestUrl === '/api/group/') {
      return { data: { success: true, data: ['default'] } }
    }
    return {
      data: { success: true, data: { items: [listedUser], total: 1 } },
    }
  })
  const root = createRootRoute()
  const auth = createRoute({ getParentRoute: () => root, id: '_authenticated' })
  const users = createRoute({
    getParentRoute: () => auth,
    path: 'users/',
    component: UsersPage,
  })
  const router = createRouter({
    routeTree: root.addChildren([auth.addChildren([users])]),
    history: createMemoryHistory({ initialEntries: [url] }),
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  clients.push(client)
  await router.load()
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  await screen.findByText('student')
  return { get, router }
}

function searchCalls(get: { mock: { calls: unknown[][] } }): URLSearchParams[] {
  return get.mock.calls
    .map((call) => String(call[0]))
    .filter((url) => url.startsWith('/api/user/search?'))
    .map((url) => new URLSearchParams(url.split('?')[1]))
}

beforeEach(() => {
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  clients.splice(0).forEach((client) => client.clear())
  useAuthStore.getState().auth.reset()
})

describe('users table profile fields', () => {
  it('without definitions keeps the plain list request, columns and filters', async () => {
    const { get } = await renderUsers([])
    await waitFor(() =>
      expect(get).toHaveBeenCalledWith('/api/user/self/profile-fields')
    )

    expect(searchCalls(get)).toEqual([])
    expect(
      screen.queryByRole('columnheader', { name: 'Academic state' })
    ).toBeNull()
    expect(screen.queryByRole('textbox', { name: 'Affiliation' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Academic state' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Status' })).toBeInTheDocument()
  })

  it('adds a column and a filter per listed definition', async () => {
    await renderUsers(definitions)

    expect(
      await screen.findByRole('columnheader', { name: 'Academic state' })
    ).toBeInTheDocument()
    expect(screen.getByText('On leave')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Affiliation' })).toBeVisible()
    expect(
      screen.getByRole('button', { name: 'Academic state' })
    ).toBeInTheDocument()
  })

  it('searches with a profile filter read from the URL', async () => {
    const url = `/users/?pf_state=${encodeURIComponent(JSON.stringify(['LEAVE']))}`
    const { get } = await renderUsers(definitions, url)

    await waitFor(() =>
      expect(searchCalls(get).map((p) => p.get('pf_state'))).toContain('LEAVE')
    )
  })

  it('searches with the selected dropdown option and records it in the URL', async () => {
    const { get, router } = await renderUsers(definitions)

    await userEvent.click(
      await screen.findByRole('button', { name: 'Academic state' })
    )
    await userEvent.click(
      await screen.findByRole('option', { name: 'Attending' })
    )

    await waitFor(() =>
      expect(searchCalls(get).map((p) => p.get('pf_state'))).toContain(
        'ATTENDING'
      )
    )
    expect(router.state.location.search).toMatchObject({
      pf_state: ['ATTENDING'],
    })
  })

  it('searches with the text filter after the debounce', async () => {
    const { get } = await renderUsers(definitions)

    await userEvent.type(
      await screen.findByRole('textbox', { name: 'Affiliation' }),
      'Soft'
    )

    await waitFor(
      () =>
        expect(searchCalls(get).map((p) => p.get('pf_affiliation'))).toContain(
          'Soft'
        ),
      { timeout: 2000 }
    )
  })
})
