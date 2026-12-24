import { expect, it } from 'vitest'
import { safeReturnTo } from './returnTo'

it.each([
  '/',
  '/new',
  '/tables',
  '/wallet',
  '/m/7K2QM9XA',
  '/sit-and-go',
  '/sit-and-go/7K2QM9XA',
  '/league',
  '/league/12',
  '/league/invite/7K2QM9XA',
  '/league/result/7K2QM9XA',
])('comes back to %s', (path) => {
  expect(safeReturnTo(path)).toBe(path)
})

it.each([
  null,
  '//evil.example',
  'https://evil.example',
  '/sit-and-go/../api',
  '/sit-and-gone',
  '/league/../api',
  '/league/invite',
])('does not lead to %s', (path) => {
  expect(safeReturnTo(path)).toBe('/')
})
