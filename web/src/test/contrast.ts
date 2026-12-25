/** WCAG contrast of two colors, to prove that the texts over the art are readable. */
export type Rgb = [number, number, number]

export function rgb(hex: string): Rgb {
  const at = (i: number) => parseInt(hex.slice(i, i + 2), 16)
  return [at(1), at(3), at(5)]
}

export const over = (top: Rgb, percent: number, under: Rgb) =>
  top.map((c, i) => (c * percent + (under[i] ?? 0) * (100 - percent)) / 100) as Rgb

function luminance(color: Rgb): number {
  const [r, g, b] = color.map((c) =>
    c / 255 <= 0.04045 ? c / 255 / 12.92 : ((c / 255 + 0.055) / 1.055) ** 2.4,
  ) as Rgb
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

export function contrast(a: Rgb, b: Rgb): number {
  const [x, y] = [luminance(a), luminance(b)]
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05)
}
