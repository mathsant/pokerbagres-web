/** Saves a file, as clicking a link to it would. */
export function downloadImage(file: File) {
  const url = URL.createObjectURL(file)
  const a = document.createElement('a')
  a.href = url
  a.download = file.name
  a.click()
  // Some browsers only start reading it after the click returns.
  setTimeout(() => {
    URL.revokeObjectURL(url)
  }, 10_000)
}

// Not every browser has these, whatever the types say.
type Sharer = Partial<Pick<Navigator, 'canShare' | 'share'>>

/**
 * A phone or tablet that can share an image. On a computer the menu of the
 * system only gets in the way of saving the file, even with a touch screen, so
 * this goes by the system and not by the pointer (spec 019, research C10).
 */
export function canShareImage(): boolean {
  const { userAgent, maxTouchPoints } = navigator
  // An iPad says it is a Mac, but no Mac has a touch screen.
  const handheld =
    /Android|iPhone|iPad|iPod/.test(userAgent) ||
    (userAgent.includes('Macintosh') && maxTouchPoints > 1)
  const nav = navigator as Sharer
  if (!handheld || !nav.share || !nav.canShare) return false
  const image = new File([], 'image.png', { type: 'image/png' })
  return nav.canShare.call(navigator, { files: [image] })
}

/**
 * Opens the share menu of the device with the image, or saves it when the
 * browser refuses. Closing the menu is not an error.
 */
export async function shareImage(file: File): Promise<'shared' | 'downloaded' | 'cancelled'> {
  try {
    await navigator.share({ files: [file] })
    return 'shared'
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') return 'cancelled'
  }
  downloadImage(file)
  return 'downloaded'
}
