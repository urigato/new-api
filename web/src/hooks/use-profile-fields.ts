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
import { useQuery } from '@tanstack/react-query'

import {
  getSelfProfileFields,
  type ProfileFieldDefinition,
  type ProfileFieldValues,
} from '@/lib/profile-fields'
import { requireServerSuccess } from '@/lib/server-error-message'

const EMPTY_DEFINITIONS: ProfileFieldDefinition[] = []
const EMPTY_VALUES: ProfileFieldValues = {}

export function useProfileFields(): {
  definitions: ProfileFieldDefinition[]
  values: ProfileFieldValues
  isLoading: boolean
} {
  const query = useQuery({
    queryKey: ['profile-fields', 'self'],
    queryFn: async () => requireServerSuccess(await getSelfProfileFields()),
    staleTime: 60 * 1000,
  })

  return {
    definitions: query.data?.data?.definitions ?? EMPTY_DEFINITIONS,
    values: query.data?.data?.values ?? EMPTY_VALUES,
    isLoading: query.isLoading,
  }
}
