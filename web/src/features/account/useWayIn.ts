import { useSearchParams } from 'react-router'
import { useConfig, useEmailStep, useMe } from '../../shared/api/queries'
import { safeReturnTo } from '../../shared/returnTo'

/**
 * What the pages of email and password share: where to go when there is
 * nothing to do here, and the request for a code of this browser, if any.
 */
export function useWayIn() {
  const [params] = useSearchParams()
  const config = useConfig()
  const me = useMe()
  const step = useEmailStep()
  const returnTo = safeReturnTo(params.get('returnTo'))
  let leaveTo: string | null = null
  if (config.data && !config.data.passwordLogin) leaveTo = '/'
  else if (me.data?.account) leaveTo = returnTo
  return {
    returnTo,
    leaveTo,
    loading: config.isPending || (leaveTo === null && (me.isPending || step.isPending)),
    googleLogin: config.data?.googleLogin,
    byCode: config.data?.emailConfirmation,
    step: step.data,
    receivedAt: step.dataUpdatedAt,
  }
}
