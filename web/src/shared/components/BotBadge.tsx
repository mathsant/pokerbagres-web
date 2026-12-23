import styles from './BotBadge.module.css'

/** The "bot" badge next to a bot's name (design/screens/table.md, "Bot"). */
export function BotBadge({ className }: { className?: string | undefined }) {
  return <span className={[styles.badge, className].filter(Boolean).join(' ')}>bot</span>
}
