import { Button } from '../../../shared/components/Button'

interface Props {
  muted: boolean
  onToggle: () => void
  onClose: () => void
}

/** Hides or shows the reactions of a person, only in this browser (RF-027). */
export function MuteButton({ muted, onToggle, onClose }: Props) {
  return (
    <Button
      variant="light"
      size="md"
      onClick={() => {
        onToggle()
        onClose()
      }}
    >
      {muted ? 'Voltar a mostrar reações' : 'Silenciar reações'}
    </Button>
  )
}
