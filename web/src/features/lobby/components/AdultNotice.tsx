import layout from '../lobby.module.css'

/** Who the site is for, and that the chips are worth nothing. */
export function AdultNotice() {
  return (
    <p className={layout.note}>
      Para maiores de 18 anos. As fichas são fictícias: não se compram, não se sacam e não valem
      prêmio.
    </p>
  )
}
