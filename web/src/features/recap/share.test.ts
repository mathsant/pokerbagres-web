import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { canShareImage, shareImage } from './share'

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
  const device = (share: () => Promise<void>) => {
    vi.stubGlobal('navigator', { share })
  }

  it('opens the menu of the device', async () => {
    const share = vi.fn(() => Promise.resolve())
    device(share)
    expect(await shareImage(file)).toBe('shared')
    expect(share).toHaveBeenCalledWith({ files: [file] })
    expect(click).not.toHaveBeenCalled()
  })

  it('does nothing when the person closes the menu', async () => {
    device(() => Promise.reject(new DOMException('closed', 'AbortError')))
    expect(await shareImage(file)).toBe('cancelled')
    expect(click).not.toHaveBeenCalled()
  })

  it('saves the image when the browser refuses to open the menu', async () => {
    device(() => Promise.reject(new DOMException('no', 'NotAllowedError')))
    expect(await shareImage(file)).toBe('downloaded')
  })
})

describe('canShareImage', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })
  const mac = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/18.0'
  it.each([
    ['an Android phone', 'Mozilla/5.0 (Linux; Android 15; Pixel 9)', 5, true, true],
    ['an iPhone', 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)', 5, true, true],
    ['an iPad', mac, 5, true, true],
    ['a Mac', mac, 0, true, false],
    ['a computer with a touch screen', 'Mozilla/5.0 (Windows NT 10.0; Win64)', 10, true, false],
    ['a phone that cannot share files', 'Mozilla/5.0 (Android 15; Mobile)', 5, false, false],
  ])('on %s', (_, userAgent, maxTouchPoints, canShare, want) => {
    vi.stubGlobal('navigator', {
      userAgent,
      maxTouchPoints,
      canShare: () => canShare,
      share: vi.fn(),
    })
    expect(canShareImage()).toBe(want)
  })

  it('on a phone with no share menu', () => {
    vi.stubGlobal('navigator', { userAgent: 'Android', maxTouchPoints: 5 })
    expect(canShareImage()).toBe(false)
  })
})
