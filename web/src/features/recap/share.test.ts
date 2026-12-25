import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { shareImage } from './share'

const file = new File(['x'], 'resenha-da-noite.png', { type: 'image/png' })

describe('shareImage', () => {
  const click = vi.fn()
  beforeEach(() => {
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(click)
    URL.createObjectURL = vi.fn(() => 'blob:x')
    URL.revokeObjectURL = vi.fn()
  })
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    click.mockReset()
  })
  const device = (canShare: boolean, share: () => Promise<void>) => {
    vi.stubGlobal('navigator', { canShare: () => canShare, share })
  }

  it('opens the menu of the device', async () => {
    const share = vi.fn(() => Promise.resolve())
    device(true, share)
    expect(await shareImage(file)).toBe('shared')
    expect(share).toHaveBeenCalledWith({ files: [file] })
    expect(click).not.toHaveBeenCalled()
  })

  it('saves the image where files cannot be shared', async () => {
    device(false, () => Promise.reject(new Error('never called')))
    expect(await shareImage(file)).toBe('downloaded')
    vi.stubGlobal('navigator', {})
    expect(await shareImage(file)).toBe('downloaded')
    expect(click).toHaveBeenCalledTimes(2)
  })

  it('does nothing when the person closes the menu', async () => {
    device(true, () => Promise.reject(new DOMException('closed', 'AbortError')))
    expect(await shareImage(file)).toBe('cancelled')
    expect(click).not.toHaveBeenCalled()
  })

  it('saves the image when the browser refuses to open the menu', async () => {
    device(true, () => Promise.reject(new DOMException('no', 'NotAllowedError')))
    expect(await shareImage(file)).toBe('downloaded')
  })
})
