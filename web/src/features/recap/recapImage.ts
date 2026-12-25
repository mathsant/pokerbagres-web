import type { Award, NightRecap, ScoreRow } from '../../generated/messages'
import { BODY, FACE, NAME, WHISKER } from '../../shared/components/catfish'
import { parseCard, SUITS } from '../../shared/components/PlayingCard'
import { formatDay, formatNet } from '../../shared/format'
import { AWARDS, awardReason, awardValue, playerName, playerNames } from './recapText'

// A tall image, read on a phone at about a third of this width: no text
// below 36 px. It is drawn here, so nothing about the table leaves the browser.
const WIDTH = 1080
const PAD = 60
const INNER = WIDTH - 2 * PAD
const BODY_FONT = '"Sofia Sans", sans-serif'
const DISPLAY_FONT = '"Sofia Sans Extra Condensed", sans-serif'
const FONTS = [
  `400 38px ${BODY_FONT}`,
  `700 38px ${BODY_FONT}`,
  `800 60px ${DISPLAY_FONT}`,
] as const
const [TEXT, STRONG, NAMES] = FONTS

type Ctx = CanvasRenderingContext2D

/** A token of the design, for the canvas. */
const token = (name: string) =>
  getComputedStyle(document.documentElement).getPropertyValue(name).trim()

/** Breaks a text at the spaces to fit a width. */
function wrap(ctx: Ctx, text: string, width: number): string[] {
  const lines: string[] = []
  let line = ''
  for (const word of text.split(' ')) {
    const longer = line ? `${line} ${word}` : word
    if (line && ctx.measureText(longer).width > width) {
      lines.push(line)
      line = word
    } else {
      line = longer
    }
  }
  lines.push(line)
  return lines
}

/** Writes a text from its top, and returns where the next thing goes. */
function write(
  ctx: Ctx,
  text: string,
  o: { x: number; y: number; width: number; font: string; color: string; line: number },
): number {
  ctx.font = o.font
  ctx.fillStyle = o.color
  let y = o.y
  for (const l of wrap(ctx, text, o.width)) {
    ctx.fillText(l, o.x, y + o.line * 0.78)
    y += o.line
  }
  return y
}

function writeRight(ctx: Ctx, text: string, x: number, y: number, font: string, color: string) {
  ctx.font = font
  ctx.fillStyle = color
  ctx.fillText(text, x - ctx.measureText(text).width, y)
}

function box(ctx: Ctx, x: number, y: number, w: number, h: number, r: number, color: string) {
  ctx.fillStyle = color
  ctx.beginPath()
  ctx.roundRect(x, y, w, h, r)
  ctx.fill()
}

/** The brand of Brand.tsx, on the same 505x110 grid. */
function drawBrand(ctx: Ctx, x: number, y: number, height: number) {
  ctx.save()
  ctx.translate(x, y)
  ctx.scale(height / 110, height / 110)
  ctx.save()
  ctx.translate(3, 0)
  ctx.scale(0.196, 0.196)
  ctx.fillStyle = token('--card-back-line')
  ctx.fill(new Path2D(WHISKER))
  ctx.fill(new Path2D(BODY + FACE), 'evenodd')
  ctx.transform(-1, 0, 0, 1, 512, 0)
  ctx.fill(new Path2D(WHISKER))
  ctx.restore()
  ctx.translate(118, 85)
  ctx.fillStyle = token('--color-text')
  ctx.fill(new Path2D(NAME))
  ctx.restore()
}

const CARD = { w: 92, h: 128 }

function drawCard(ctx: Ctx, card: string, x: number, y: number) {
  const parsed = parseCard(card)
  if (!parsed) return
  const suit = SUITS[parsed.suit]
  const color = token(suit.red ? '--card-red' : '--card-black')
  box(ctx, x, y, CARD.w, CARD.h, 10, token('--color-white'))
  ctx.font = `800 62px ${DISPLAY_FONT}`
  ctx.fillStyle = color
  ctx.fillText(parsed.rank, x + 10, y + 56)
  ctx.save()
  ctx.translate(x + CARD.w - 58, y + CARD.h - 58)
  ctx.scale(2, 2)
  ctx.fill(new Path2D(suit.path))
  ctx.restore()
}

/** One award from y down; returns its bottom. */
function drawAward(ctx: Ctx, award: Award, top: number, height: number): number {
  const { title, emoji } = AWARDS[award.kind]
  box(ctx, PAD, top, INNER, height, 28, token('--color-surface'))
  const x = PAD + 132
  const right = PAD + INNER - 32
  ctx.font = `76px ${BODY_FONT}`
  ctx.fillStyle = token('--color-text')
  ctx.fillText(emoji, PAD + 26, top + 96)
  let y = write(ctx, title, {
    x,
    y: top + 24,
    width: right - x,
    font: STRONG,
    color: token('--color-accent'),
    line: 46,
  })
  const value = awardValue(award)
  ctx.font = NAMES
  const valueWidth = value ? ctx.measureText(value).width + 28 : 0
  if (value) writeRight(ctx, value, right, y + 48, NAMES, token('--color-text'))
  y = write(ctx, playerNames(award.players), {
    x,
    y,
    width: right - x - valueWidth,
    font: NAMES,
    color: token('--color-text'),
    line: 62,
  })
  y = write(ctx, awardReason(award), {
    x,
    y: y + 4,
    width: right - x,
    font: TEXT,
    color: token('--color-text-muted'),
    line: 46,
  })
  if (award.kind === 'bad_beat') {
    y += 14
    let cx = x
    for (const c of award.players[0]?.holeCards ?? []) {
      drawCard(ctx, c, cx, y)
      cx += CARD.w + 8
    }
    cx += 28
    for (const c of award.board ?? []) {
      drawCard(ctx, c, cx, y)
      cx += CARD.w + 8
    }
    y += CARD.h
  }
  return y + 24
}

/** Draws everything and returns the height it took. */
function draw(ctx: Ctx, recap: NightRecap, scoreboard: ScoreRow[], heights: number[]): number {
  drawBrand(ctx, PAD, PAD, 84)
  const text = token('--color-text')
  const soft = token('--color-text-soft')
  let y = write(ctx, 'Resenha da noite', {
    x: PAD,
    y: PAD + 112,
    width: INNER,
    font: `800 124px ${DISPLAY_FONT}`,
    color: text,
    line: 122,
  })
  y = write(ctx, `${recap.tableName} · ${formatDay(recap.startedAt)} · ${recap.hands} mãos`, {
    x: PAD,
    y,
    width: INNER,
    font: TEXT,
    color: soft,
    line: 50,
  })
  y += 28
  recap.awards.forEach((a, i) => {
    const bottom = drawAward(ctx, a, y, heights[i] ?? 0)
    heights[i] = bottom - y
    y = bottom + 18
  })
  y += 22
  scoreboard.slice(0, 3).forEach((r, i) => {
    const line = y + 46
    ctx.font = NAMES
    ctx.fillStyle = text
    // At a table without rebuy that had a winner, the place is the one of the match.
    const place = scoreboard[0]?.position === 1 ? r.position : i + 1
    ctx.fillText(`${place}º  ${playerName(r)}`, PAD + 32, line)
    writeRight(ctx, formatNet(r.net), PAD + INNER - 32, line, NAMES, text)
    y += 68
  })
  y = write(ctx, 'Só de brincadeira: as fichas são fictícias e não têm valor real.', {
    x: PAD + 32,
    y: y + 20,
    width: INNER - 64,
    font: `400 36px ${BODY_FONT}`,
    color: soft,
    line: 46,
  })
  return y + PAD - 10
}

/** The recap as an image to share: awards, the first three places and the brand. */
export async function recapImage(recap: NightRecap, scoreboard: ScoreRow[]): Promise<File> {
  // Without the fonts of the site, the ones of the device do.
  await Promise.all(FONTS.map((f) => document.fonts.load(f, 'Resenha ã'))).catch(() => undefined)
  const canvas = document.createElement('canvas')
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('no canvas')
  // The first time only measures: the boxes and the canvas get their heights.
  const heights: number[] = []
  canvas.width = WIDTH
  canvas.height = 1
  canvas.height = Math.ceil(draw(ctx, recap, scoreboard, heights))
  ctx.fillStyle = token('--color-bg')
  ctx.fillRect(0, 0, WIDTH, canvas.height)
  draw(ctx, recap, scoreboard, heights)
  const blob = await new Promise<Blob | null>((done) => {
    canvas.toBlob(done, 'image/png')
  })
  if (!blob) throw new Error('no image')
  return new File([blob], 'resenha-da-noite.png', { type: 'image/png' })
}
