/** Saves a file, as clicking a link to it would. */
function download(file: File) {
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

/**
 * Opens the share menu of the device with the image, or saves it where there
 * is none. Closing the menu is not an error.
 */
export async function shareImage(file: File): Promise<'shared' | 'downloaded' | 'cancelled'> {
  const data = { files: [file] }
  // Not every browser has these, whatever the types say.
  const nav = navigator as Partial<Pick<Navigator, 'canShare' | 'share'>>
  if (nav.share && nav.canShare?.call(navigator, data)) {
    try {
      await nav.share.call(navigator, data)
      return 'shared'
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') return 'cancelled'
    }
  }
  download(file)
  return 'downloaded'
}
