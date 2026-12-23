import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query'
import type {
  CreateTableRequest,
  EmailStep,
  Guest,
  Me,
  SeatRequest,
} from '../../generated/messages'
import { api, ApiError } from './client'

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
    mutationFn: (req: SeatRequest) => api.seat(code, req),
    // Sitting at a wallet table moves chips, and a refusal means that the
    // balance or the limits on screen were old.
    onSettled: (_data, error, req) => {
      if (error && req.amount === undefined) return
      if (req.amount !== undefined) void client.invalidateQueries({ queryKey: ME })
      return client.invalidateQueries({ queryKey: tableQueryKey(code) })
    },
  })
}

export const ME = ['me'] as const
const ENTRIES = ['wallet-entries'] as const

/**
 * Who is signed in, only with accounts on. Asked again when the tab is shown,
 * so a balance changed elsewhere does not stay old.
 */
export function useMe() {
  const config = useConfig()
  return useQuery({
    queryKey: ME,
    queryFn: api.me,
    enabled: config.data?.accounts === true,
    refetchOnWindowFocus: true,
  })
}

/** The statement, newest first, a page at a time (RF-020). */
export function useWalletEntries() {
  return useInfiniteQuery({
    queryKey: ENTRIES,
    queryFn: ({ pageParam }) => api.walletEntries(pageParam),
    initialPageParam: null as number | null,
    getNextPageParam: (last) => last.nextBefore ?? null,
    refetchOnWindowFocus: true,
  })
}

/** The person changed: nothing of the previous one may stay on screen. */
function signedAs(client: QueryClient, me: Me | Guest) {
  client.removeQueries({ queryKey: ENTRIES })
  client.setQueryData(ME, me)
  // "you" of each table is another one now.
  void client.invalidateQueries({ queryKey: ['table'] })
}

export function useCreateAccount() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.createAccount,
    onSuccess: (me) => {
      signedAs(client, me)
      client.setQueryData(EMAIL_STEP, NO_STEP)
    },
  })
}

export function useRenameAccount() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.renameAccount,
    onSuccess: (me) => {
      client.setQueryData(ME, me)
    },
  })
}

export function useSignOut() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.signOut,
    onSuccess: () => {
      signedAs(client, { account: null })
    },
  })
}

export function useDeleteAccount() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.deleteAccount,
    onSuccess: () => {
      signedAs(client, { account: null })
    },
  })
}

export function useCollectRefill() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.collectRefill,
    onSuccess: (me) => {
      client.setQueryData(ME, me)
    },
    // Collected in another tab, or signed out: show what is true now.
    onError: () => client.invalidateQueries({ queryKey: ME }),
    onSettled: () => client.invalidateQueries({ queryKey: ENTRIES }),
  })
}

const EMAIL_STEP = ['email-step'] as const
const NO_STEP: EmailStep = { purpose: '', email: '', confirmed: false, resendInMs: 0 }

/**
 * The request for a code of this browser, which survives a reload. Asked only
 * with email turned on.
 */
export function useEmailStep() {
  const config = useConfig()
  return useQuery({
    queryKey: EMAIL_STEP,
    queryFn: api.emailStep,
    enabled: config.data?.passwordLogin === true,
  })
}

/** After asking for a code, or for another one: the answer is the new step. */
function followStep(client: QueryClient) {
  return {
    onSuccess: (step: EmailStep) => {
      client.setQueryData(EMAIL_STEP, step)
    },
    onError: (err: Error) => forgetExpired(client, err),
  }
}

/** The request is gone: the page goes back to its first step. */
function forgetExpired(client: QueryClient, err: Error) {
  if (err instanceof ApiError && err.code === 'email_flow_expired') {
    return client.invalidateQueries({ queryKey: EMAIL_STEP })
  }
  return undefined
}

export function useEmailSignup() {
  return useMutation({ mutationFn: api.emailSignup, ...followStep(useQueryClient()) })
}

export function useEmailReset() {
  return useMutation({ mutationFn: api.emailReset, ...followStep(useQueryClient()) })
}

export function useEmailCreatePassword() {
  return useMutation({ mutationFn: api.emailCreatePassword, ...followStep(useQueryClient()) })
}

export function useResendCode() {
  return useMutation({ mutationFn: api.resendCode, ...followStep(useQueryClient()) })
}

export function useCancelEmail() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.cancelEmail,
    onSuccess: () => {
      client.setQueryData(EMAIL_STEP, NO_STEP)
    },
  })
}

export function useConfirmCode() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.confirmCode,
    onSuccess: ({ me }) => {
      if (me) signedAs(client, me)
      client.setQueryData(EMAIL_STEP, (step: EmailStep | undefined) =>
        me ? NO_STEP : { ...(step ?? NO_STEP), confirmed: true },
      )
    },
    onError: (err) => forgetExpired(client, err),
  })
}

export function usePasswordLogin() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.passwordLogin,
    onSuccess: (me) => {
      signedAs(client, me)
    },
  })
}

export function useChangePassword() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.changePassword,
    onSuccess: (me) => {
      client.setQueryData(ME, me)
    },
  })
}
