import { Link } from 'react-router'
import { TopBar } from '../../shared/components/TopBar'
import layout from '../lobby/lobby.module.css'
import styles from './account.module.css'

// Fill in before turning accounts on in production
// (specs/006-accounts-wallet/quickstart.md, "Antes de ligar em produção").
const CONTACT = '[contato do responsável: preencher antes de ligar as contas]'

/** What an account keeps, why, for how long and how to delete it (RF-012). */
export function PrivacyPage() {
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <div className={[layout.stack, styles.text].join(' ')}>
          <h1 className={layout.h1}>Privacidade</h1>
          <p className={layout.lead}>
            A conta é opcional. Quem joga como convidado não informa nome, e-mail nem conta do
            Google.
          </p>
          <section>
            <h2>O que fica guardado na conta</h2>
            <ul>
              <li>O identificador da sua conta do Google, para reconhecer você ao entrar.</li>
              <li>
                O e-mail do Google, para você saber com qual conta entrou. Só você vê, na Carteira.
              </li>
              <li>O apelido que você escolheu, que os outros jogadores veem.</li>
              <li>Suas fichas fictícias: saldo, recargas, e entradas e saídas das mesas.</li>
            </ul>
            <p>
              Seu nome, sua foto e sua senha do Google não são guardados. Nada é vendido nem usado
              para anúncios.
            </p>
          </section>
          <section>
            <h2>Cookies</h2>
            <p>
              Um cookie mantém sua conta aberta neste navegador por 30 dias desde o último uso.
              Outro reconhece o convidado na mesa. Não há cookies de publicidade.
            </p>
          </section>
          <section>
            <h2>Por quanto tempo e como apagar</h2>
            <p>
              Os dados ficam enquanto a conta existir. Em <Link to="/wallet">Carteira</Link>,
              “Apagar conta” remove na hora o identificador, o e-mail e o apelido. Os movimentos de
              fichas continuam no registro, sem ligação com você.
            </p>
          </section>
          <section>
            <h2>Contato</h2>
            <p>Dúvidas ou pedidos sobre seus dados: {CONTACT}</p>
          </section>
          <p>
            <Link to="/">Voltar ao Início</Link>
          </p>
        </div>
      </main>
    </div>
  )
}
