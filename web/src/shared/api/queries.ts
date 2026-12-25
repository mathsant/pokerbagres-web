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
    // Who created a table without rebuy may start it with no seat, so with no
    // socket to tell that people arrived (spec 017).
    refetchInterval: ({ state: { data } }) =>
      data?.noRebuy && data.you.isHost && !data.you.seated && !data.matchStarted ? 3000 : false,
  })
}

export function useStartMatch(code: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: () => api.startMatch(code),
    onSettled: () => client.invalidateQueries({ queryKey: tableQueryKey(code) }),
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

const SIT_AND_GO = ['sit-and-go'] as const

/** The open tournaments, asked again every 3 s while the tab is visible (RF-005). */
export function useSitAndGoList() {
  const config = useConfig()
  return useQuery({
    queryKey: SIT_AND_GO,
    queryFn: api.sitAndGo,
    enabled: config.data?.sitAndGo === true,
    refetchInterval: 3000,
    retry: false,
  })
}

/** Enters or leaves a queue; the answer has the new balance. */
export function useSitAndGoEntry() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ id, join }: { id: number; join: boolean }) =>
      join ? api.joinSitAndGo(id) : api.leaveSitAndGo(id),
    onSuccess: (me) => {
      client.setQueryData(ME, me)
    },
    // Full, started or changed in another tab: show what is true now.
    onError: () => client.invalidateQueries({ queryKey: ME }),
    onSettled: () => {
      void client.invalidateQueries({ queryKey: ENTRIES })
      return client.invalidateQueries({ queryKey: SIT_AND_GO })
    },
  })
}

/** How a tournament went, asked again while it is played (RF-028). */
export function useSitAndGoResult(code: string) {
  return useQuery({
    queryKey: ['sit-and-go-result', code],
    queryFn: () => api.sitAndGoResult(code),
    refetchInterval: (query) => (query.state.data?.status === 'playing' ? 3000 : false),
    retry: false,
  })
}

/** Everything about leagues, which only their members see. */
export const LEAGUES = ['leagues'] as const

export function useLeagues() {
  const config = useConfig()
  const me = useMe()
  return useQuery({
    queryKey: [...LEAGUES, 'list'],
    queryFn: api.leagues,
    enabled: config.data?.leagues === true && !!me.data?.account,
    refetchOnWindowFocus: true,
  })
}

/** A league, asked again every 5 s while the tab is visible. */
export function useLeague(id: number) {
  return useQuery({
    queryKey: [...LEAGUES, 'league', id],
    queryFn: () => api.league(id),
    refetchInterval: 5000,
    retry: false,
  })
}

/** One of the changes to a league; the page then shows what is true now. */
export function useLeagueAction() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (change: () => Promise<unknown>) => change(),
    onSettled: () => client.invalidateQueries({ queryKey: LEAGUES }),
  })
}

export function useCreateLeague() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ name, matches }: { name: string; matches: number }) =>
      api.createLeague(name, matches),
    onSuccess: () => client.invalidateQueries({ queryKey: LEAGUES }),
  })
}

export function useLeagueInvite(code: string) {
  return useQuery({
    queryKey: [...LEAGUES, 'invite', code],
    queryFn: () => api.leagueInvite(code),
    retry: false,
  })
}

export function useJoinLeague() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.joinLeague,
    onSuccess: () => client.invalidateQueries({ queryKey: LEAGUES }),
  })
}

/** How a match went, asked again while it is played. */
export function useLeagueResult(code: string) {
  return useQuery({
    queryKey: [...LEAGUES, 'result', code],
    queryFn: () => api.leagueResult(code),
    refetchInterval: (query) => (query.state.data?.status === 'playing' ? 3000 : false),
    retry: false,
  })
}

/** The person changed: nothing of the previous one may stay on screen. */
function signedAs(client: QueryClient, me: Me | Guest) {
  client.removeQueries({ queryKey: ENTRIES })
  client.removeQueries({ queryKey: ['sit-and-go-result'] })
  client.removeQueries({ queryKey: LEAGUES })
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
