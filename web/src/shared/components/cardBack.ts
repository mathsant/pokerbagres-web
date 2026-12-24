import { createContext } from 'react'

/**
 * Address of the art on the back of the cards inside; null for the one that
 * PlayingCard draws by itself (design/components.md#cardback).
 */
export const CardBackArt = createContext<string | null>(null)
