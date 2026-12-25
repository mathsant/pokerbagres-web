let webgl: boolean | undefined

/** Whether this device draws 3D. Asked once: each answer costs a context. */
export function has3D(): boolean {
  webgl ??= checkWebGL()
  return webgl
}

function checkWebGL(): boolean {
  if (typeof WebGL2RenderingContext === 'undefined') return false
  try {
    const gl = document.createElement('canvas').getContext('webgl2')
    gl?.getExtension('WEBGL_lose_context')?.loseContext()
    return gl !== null
  } catch {
    return false
  }
}

export const prefersReducedMotion = () =>
  typeof window.matchMedia === 'function' &&
  window.matchMedia('(prefers-reduced-motion: reduce)').matches
