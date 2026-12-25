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
import z from 'zod'

const PROFILE_FILTER_PREFIX = 'pf_'

const usersBaseSearchSchema = z.object({
  page: z.number().optional().catch(1),
  pageSize: z.number().optional().catch(undefined),
  filter: z.string().optional().catch(''),
  status: z
    .array(z.enum(['-1', '1', '2']))
    .optional()
    .catch([]),
  role: z
    .array(z.enum(['1', '10', '100']))
    .optional()
    .catch([]),
  group: z.array(z.string()).optional().catch([]),
})

const profileFilterValueSchema = z.union([z.string(), z.array(z.string())])

// Profile field keys are admin-defined, so `pf_<key>` parameters cannot be
// listed up front. Keep the ones holding a string or a string array and drop
// every other unknown key, as the plain object schema did.
export const usersSearchSchema = z
  .looseObject(usersBaseSearchSchema.shape)
  .transform((search) => {
    const result: Record<string, unknown> = {}
    for (const [key, value] of Object.entries(search)) {
      if (key in usersBaseSearchSchema.shape) {
        result[key] = value
        continue
      }
      if (!key.startsWith(PROFILE_FILTER_PREFIX)) continue
      const parsed = profileFilterValueSchema.safeParse(value)
      if (parsed.success) result[key] = parsed.data
    }
    return result as z.output<typeof usersBaseSearchSchema> &
      Record<`pf_${string}`, string | string[] | undefined>
  })
