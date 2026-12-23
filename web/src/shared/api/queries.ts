import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { CreateTableRequest } from '../../generated/messages'
import { api } from './client'

export function useConfig() {
  return useQuery({ queryKey: ['config'], queryFn: api.config, staleTime: Infinity })
}

/** The public tables, asked again every 3 s while the tab is visible (RF-014). */
export function useOpenTables() {
  return useQuery({
    queryKey: ['open-tables'],
    queryFn: api.openTables,
    refetchInterval: 3000,
    // The next round is the retry.
    retry: false,
  })
}

export function useCreateTable() {
  return useMutation({ mutationFn: (req: CreateTableRequest) => api.createTable(req) })
}

export function tableQueryKey(code: string) {
  return ['table', code] as const
}

export function useTableSummary(code: string) {
  return useQuery({
    queryKey: tableQueryKey(code),
    queryFn: () => api.table(code),
    retry: false,
    // TableRoute and JoinTablePage both watch this query: a new watcher
    // must not fetch a refused invite again, or the two pages swap forever.
    retryOnMount: false,
  })
}

export function useSeat(code: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (nickname: string) => api.seat(code, { nickname }),
    onSuccess: () => client.invalidateQueries({ queryKey: tableQueryKey(code) }),
  })
}
