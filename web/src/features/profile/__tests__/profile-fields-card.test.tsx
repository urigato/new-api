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

import { useProfileFields } from '@/hooks/use-profile-fields'
import {
  updateSelfProfileFields,
  type ProfileFieldDefinition,
} from '@/lib/profile-fields'

import { ProfileFieldsCard } from '../components/profile-fields-card'

vi.mock('@/hooks/use-profile-fields', () => ({ useProfileFields: vi.fn() }))
vi.mock('@/lib/profile-fields', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/profile-fields')>()),
  updateSelfProfileFields: vi.fn(),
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
const values = { affiliation: 'Software', nickname: 'old' }

function renderCard(definitions: ProfileFieldDefinition[]) {
  vi.mocked(useProfileFields).mockReturnValue({
    definitions,
    values,
    isLoading: false,
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const invalidate = vi.spyOn(client, 'invalidateQueries')
  const view = render(
    <QueryClientProvider client={client}>
      <ProfileFieldsCard />
    </QueryClientProvider>
  )
  return { ...view, invalidate }
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.mocked(updateSelfProfileFields).mockReset()
})

describe('ProfileFieldsCard', () => {
  it('renders nothing when no profile fields are defined', () => {
    const view = renderCard([])

    expect(view.container).toBeEmptyDOMElement()
  })

  it('shows a read-only field as text without an input', () => {
    renderCard([affiliation])

    expect(screen.getByText('Affiliation')).toBeInTheDocument()
    expect(screen.getByText('Software')).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })

  it('has no save button when no field is editable', () => {
    renderCard([affiliation])

    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('sends only the changed editable key and refreshes the self query', async () => {
    vi.mocked(updateSelfProfileFields).mockResolvedValue({ success: true })
    const user = userEvent.setup()
    const view = renderCard([affiliation, nickname])

    const input = screen.getByLabelText('Nickname')
    await user.clear(input)
    await user.type(input, '새 값')
    await user.click(screen.getByRole('button'))

    await waitFor(() =>
      expect(updateSelfProfileFields).toHaveBeenCalledTimes(1)
    )
    expect(updateSelfProfileFields).toHaveBeenCalledWith({ nickname: '새 값' })
    await waitFor(() =>
      expect(view.invalidate).toHaveBeenCalledWith({
        queryKey: ['profile-fields', 'self'],
      })
    )
  })

  it('shows the server message when saving fails', async () => {
    vi.mocked(updateSelfProfileFields).mockResolvedValue({
      success: false,
      message: 'Profile field is not editable',
    })
    const toastError = vi.spyOn(toast, 'error')
    const user = userEvent.setup()
    renderCard([nickname])

    await user.type(screen.getByLabelText('Nickname'), 'x')
    await user.click(screen.getByRole('button'))

    await waitFor(() =>
      expect(toastError).toHaveBeenCalledWith('Profile field is not editable')
    )
  })
})
