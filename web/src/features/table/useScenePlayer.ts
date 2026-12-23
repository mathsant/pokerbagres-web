import { useEffect, useLayoutEffect, type RefObject } from 'react'
import { playMotions } from './animations/playMotions'
import { geometry, screenPosition, type Mode } from './layout'
import { playSound } from './sound'
import { useTableStore } from './tableStore'

/**
 * Runs the scene of the store on what `root` drew: movement, sounds and the
 * time of each frame. Any change of frame cuts what was left of the last one.
 */
export function useScenePlayer(root: RefObject<HTMLElement | null>, mode: Mode) {
  const id = useTableStore((s) => s.scene?.id)
  const index = useTableStore((s) => s.scene?.index)

  // The other composition has other places: go straight to the end (RF-015).
  useLayoutEffect(
    () => () => {
      useTableStore.getState().finishScene()
    },
    [mode],
  )

  useEffect(() => {
    const onHide = () => {
      if (document.hidden) useTableStore.getState().finishScene()
    }
    document.addEventListener('visibilitychange', onHide)
    return () => {
      document.removeEventListener('visibilitychange', onHide)
    }
  }, [])

  useLayoutEffect(() => {
    const { scene, advanceScene } = useTableStore.getState()
    // Only the id and the index start a frame: new data for the same one does not.
    if (!root.current || !scene || scene.id !== id || scene.index !== index) return
    const frame = scene.frames[index]
    if (!frame) return
    const { table, you } = frame.view
    const position = (seat: number) => screenPosition(seat, you.seat, table.seatCount)
    const stop = playMotions(frame.motions, {
      root: root.current,
      g: geometry(mode),
      position,
      mySeat: you.seat,
      dealer: position(table.dealerSeat),
    })
    const timers = frame.sounds.map(({ kind, at }) => setTimeout(playSound, at, kind))
    timers.push(setTimeout(advanceScene, frame.ms, scene.id))
    return () => {
      stop()
      timers.forEach(clearTimeout)
    }
  }, [root, mode, id, index])
}
