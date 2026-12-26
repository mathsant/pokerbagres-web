import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { BotBadge } from '../../shared/components/BotBadge'
import { Brand } from '../../shared/components/Brand'
import { Button } from '../../shared/components/Button'
import { Chip } from '../../shared/components/Chip'
import { MiniTable, type MiniSeat } from '../../shared/components/MiniTable'
import { PlayingCard } from '../../shared/components/PlayingCard'
import { avatarColor } from '../../shared/components/avatar'
import { BODY, WHISKER } from '../../shared/components/catfish'
import { HeroTable } from './HeroTable'
import { PhoneTable } from './PhoneTable'
import { RecapSection } from './RecapSection'
import { Sample } from './Sample'
import styles from './landing.module.css'

/** What comes after the opening of the landing page (design/screens/landing.md). */
export function LandingSections() {
  return (
    <>
      <Steps />
      <AtTheTable />
      <RecapSection />
      <FakeChips />
      <Questions />
      <Closing />
    </>
  )
}

function Steps() {
  return (
    <section className={[styles.wrap, styles.steps].join(' ')}>
      <div className={styles.stepsTitle}>
        <h2 className={styles.h2}>Do link à mesa em três passos</h2>
      </div>
      <ol className={styles.stepList}>
        <Step n={1} title="Crie a mesa" text="Escolha os blinds e quantos lugares ela tem.">
          <div className={styles.blinds}>
            <span>10/20</span>
            <span className={styles.chosen}>25/50</span>
            <span>50/100</span>
            <span>100/200</span>
          </div>
        </Step>
        <Step n={2} title="Mande o link no grupo" text="Quem recebe só precisa tocar nele.">
          <div className={styles.message}>
            Bora? Mesa de terça, blinds 25/50
            <span className={styles.link}>{`${window.location.host}/m/7K2Q-M9XA`}</span>
          </div>
        </Step>
        <Step n={3} title="Entre com um apelido" text="Cada um escolhe o seu, senta e joga.">
          <div className={styles.nickname}>
            <span className={styles.field}>Tubarão</span>
            <span className={styles.sit}>Sentar</span>
          </div>
        </Step>
      </ol>
    </section>
  )
}

function Step(props: { n: number; title: string; text: string; children: ReactNode }) {
  return (
    <li className={styles.step}>
      <div className={styles.stepText}>
        <span aria-hidden="true" className={styles.number}>
          {props.n}
        </span>
        <Text title={props.title}>{props.text}</Text>
      </div>
      <Sample className={styles.stepSample}>{props.children}</Sample>
    </li>
  )
}

function Text({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className={styles.text}>
      <h3 className={styles.h3}>{title}</h3>
      <p>{children}</p>
    </div>
  )
}

const SEATS: (MiniSeat | null)[] = [
  { initial: 'V', color: 'var(--color-avatar-me)', caption: 'você' },
  { initial: 'R', color: avatarColor(0), caption: 'Rafa' },
  { initial: 'B', color: avatarColor(1), caption: 'Bia' },
  { initial: 'P', color: avatarColor(2), caption: 'bot' },
  { initial: 'D', color: avatarColor(3), caption: 'Duda' },
  null,
]

const BOTS = [
  { name: 'Piaba', level: 'Fácil', color: avatarColor(0) },
  { name: 'Traíra', level: 'Médio', color: avatarColor(1) },
  { name: 'Dourado', level: 'Difícil', color: avatarColor(4) },
]

const REACTIONS = [
  { name: 'Bia', emoji: '👏', color: avatarColor(1) },
  { name: 'Rafa', emoji: '😱', color: avatarColor(0) },
]

function AtTheTable() {
  return (
    <section className={styles.features}>
      <div className={[styles.wrap, styles.featuresTop].join(' ')}>
        <h2 className={styles.h2}>O que tem na mesa</h2>
        <div className={styles.feature}>
          <Sample className={styles.wide}>
            <MiniTable seats={SEATS} piles={[675, 3375]} />
          </Sample>
          <Text title="De 2 a 6 lugares">Dá para jogar mano a mano ou encher a mesa.</Text>
        </div>
        <div className={[styles.feature, styles.reversed].join(' ')}>
          <Text title="Bots para completar">
            Faltou gente? Coloque bots em três níveis: Fácil, Médio e Difícil.
          </Text>
          <Sample className={[styles.wide, styles.bots].join(' ')}>
            {BOTS.map((b) => (
              <div key={b.name} className={styles.bot}>
                <span className={styles.avatar} style={{ background: b.color }}>
                  {b.name.charAt(0)}
                </span>
                {b.name}
                <BotBadge />
                <span className={styles.level}>{b.level}</span>
              </div>
            ))}
          </Sample>
        </div>
      </div>
      <div className={styles.band}>
        <div className={[styles.wrap, styles.bandInner].join(' ')}>
          <Sample className={styles.fan}>
            <PlayingCard card="Ah" width={104} />
            <PlayingCard card="Qs" width={104} />
            <PlayingCard card="Td" width={104} />
            <PlayingCard width={104} />
          </Sample>
          <Text title="Fichas, cartas, sons e reações">
            As cartas voam do dealer e viram na sua frente. As fichas estalam no feltro. E dá para
            reagir na hora.
          </Text>
          <Sample className={styles.bandSamples}>
            <div className={styles.chips}>
              {[25, 100, 500, 1000].map((amount) => (
                <Chip key={amount} amount={amount} size={74} />
              ))}
            </div>
            <div className={styles.reactions}>
              {REACTIONS.map((r) => (
                <span key={r.name} className={styles.reaction}>
                  <span className={styles.avatar} style={{ background: r.color }}>
                    {r.name.charAt(0)}
                  </span>
                  {r.name}
                  <span className={styles.emoji}>{r.emoji}</span>
                </span>
              ))}
            </div>
          </Sample>
        </div>
      </div>
      <div className={[styles.wrap, styles.featuresEnd].join(' ')}>
        <Text title="Celular e computador">
          Em pé no celular, deitada no computador. É a mesma mesa: cada um joga de onde estiver.
        </Text>
        <Sample className={styles.screens}>
          <div className={styles.computer}>
            <HeroTable />
          </div>
          <div className={styles.phone}>
            <PhoneTable />
          </div>
        </Sample>
      </div>
    </section>
  )
}

function FakeChips() {
  return (
    <section className={styles.fake}>
      <div className={[styles.wrap, styles.fakeInner].join(' ')}>
        <div className={styles.fakeText}>
          <h2 className={styles.h2}>Aqui a ficha é de mentira</h2>
          <p>Ela não tem valor real. Não há compra, venda, saque nem prêmio.</p>
          <p>Quando a mesa fecha, as fichas dela somem.</p>
        </div>
        <Sample className={styles.fading}>
          {[500, 100, 25, 5, 1].map((amount) => (
            <Chip key={amount} amount={amount} size={136} />
          ))}
        </Sample>
      </div>
    </section>
  )
}

const QUESTIONS = [
  { question: 'Preciso criar conta?', answer: 'Não.', detail: 'Só um apelido.' },
  {
    question: 'Preciso instalar algo?',
    answer: 'Não.',
    detail: 'Abre no navegador do celular ou do computador.',
  },
  { question: 'Vale dinheiro?', answer: 'Não.', detail: 'As fichas são de mentira.' },
  {
    question: 'Falta gente, e agora?',
    answer: 'Complete com bots.',
    detail: 'Eles cedem o lugar quando alguém chega.',
  },
]

function Questions() {
  return (
    <section className={[styles.wrap, styles.questions].join(' ')}>
      <h2 className={styles.h2}>Perguntas curtas</h2>
      <dl>
        {QUESTIONS.map((q) => (
          <div key={q.question} className={styles.question}>
            <dt>{q.question}</dt>
            <dd>
              <strong>{q.answer}</strong> <span>{q.detail}</span>
            </dd>
          </div>
        ))}
      </dl>
    </section>
  )
}

function Closing() {
  return (
    <section className={styles.closing}>
      <div className={[styles.wrap, styles.closingInner].join(' ')}>
        <svg aria-hidden="true" viewBox="-14 26 540 456" className={styles.mark}>
          <g style={{ fill: 'var(--card-back-line)' }}>
            <path d={WHISKER} />
            <path d={WHISKER} transform="matrix(-1 0 0 1 512 0)" />
            <path d={BODY} />
          </g>
          <g style={{ fill: 'var(--card-back-center)' }}>
            <circle cx="146" cy="286" r="17" />
            <circle cx="366" cy="286" r="17" />
          </g>
          <path
            d="M150 336C196 358 316 358 362 336"
            fill="none"
            style={{ stroke: 'var(--card-back-center)' }}
            strokeWidth="16"
            strokeLinecap="round"
          />
        </svg>
        <div className={styles.closingText}>
          <h2 className={styles.h2}>Todo grupo tem um bagre. Chame o seu</h2>
          <Button to="/new" size="xl" fullWidth className={styles.closingButton}>
            Criar mesa
          </Button>
        </div>
      </div>
    </section>
  )
}

export function LandingFooter() {
  return (
    <footer className={[styles.wrap, styles.footer].join(' ')}>
      <Brand className={styles.footerBrand} />
      <span>Para maiores de 18 anos</span>
      <Link to="/privacy" className={styles.privacy}>
        Privacidade
      </Link>
    </footer>
  )
}
