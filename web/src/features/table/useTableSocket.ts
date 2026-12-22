import { useEffect } from 'react'
import { TableSocket } from '../../shared/api/socket'
import { useTableStore, type ServerMessage } from './tableStore'

/** Opens the table socket while the page is mounted and feeds the store. */
export function useTableSocket(code: string) {
  useEffect(() => {
    const store = useTableStore.getState()
    store.reset()
    const socket = new TableSocket(code, {
      onMessage: (data) => {
        useTableStore.getState().receive(data as ServerMessage)
      },
      onStatus: (status, closeCode) => {
        useTableStore.getState().setStatus(status, closeCode)
      },
    })
    store.setSender((msg) => socket.send(msg))
    socket.connect()
    return () => {
      socket.close()
      useTableStore.getState().setSender(null)
    }
  }, [code])
}
