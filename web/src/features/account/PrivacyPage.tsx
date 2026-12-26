import { Link } from 'react-router'
import { useConfig } from '../../shared/api/queries'
import { TopBar } from '../../shared/components/TopBar'
import layout from '../lobby/lobby.module.css'
import styles from './account.module.css'

const CONTACT_URL = 'https://github.com/mathsant/pokerbagres-web/issues'
// Fill in before turning EMAIL_CONFIRMATION on in production.
const MAIL_SERVICE = '[serviço de e-mail: preencher antes de ligar a entrada com senha]'

/** What an account keeps, why, for how long and how to delete it (RF-012). */
export function PrivacyPage() {
  const config = useConfig().data
  const byEmail = config?.passwordLogin
  const byCode = config?.emailConfirmation
  const byGoogle = config?.googleLogin
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <div className={[layout.stack, styles.text].join(' ')}>
          <h1 className={layout.h1}>Privacidade</h1>
          <p className={layout.lead}>
            A conta é opcional. Quem joga como convidado não informa nome nem e-mail
            {byGoogle && ', nem conta do Google'}.
          </p>
          <section>
            <h2>O que fica guardado na conta</h2>
            <ul>
              {byGoogle && (
                <li>
                  O identificador da sua conta do Google, se você entra com ela, para reconhecer
                  você.
                </li>
              )}
              <li>Seu e-mail, para reconhecer sua conta. Só você vê, na Carteira.</li>
              {byEmail && (
                <li>
                  Sua senha, se você criar uma, embaralhada de um jeito que ninguém consegue ler.
                </li>
              )}
              <li>O apelido que você escolheu, que os outros jogadores veem.</li>
              <li>Suas fichas fictícias: saldo, recargas, e entradas e saídas das mesas.</li>
              {config?.sitAndGo && (
                <li>
                  Os Sit & Go que você jogou: posição e prêmio. Só quem jogou a mesma partida vê o
                  resultado, com seu apelido.
                </li>
              )}
              {config?.leagues && (
                <li>
                  As ligas em que você está, as partidas em que confirmou presença e suas posições.
                  Só os membros da liga e quem jogou a partida veem isso, com seu apelido.
                </li>
              )}
            </ul>
            <p>
              {byGoogle && 'Seu nome, sua foto e sua senha do Google não são guardados. '}
              Nada é vendido nem usado para anúncios.
            </p>
          </section>
          {byEmail && (
            <section>
              <h2>Entrada com e-mail e senha</h2>
              <ul>
                {byCode && (
                  <li>
                    Enviamos e-mail só com o código para confirmar o cadastro ou para criar ou
                    trocar a senha. A entrega é feita por {MAIL_SERVICE}, que recebe seu endereço
                    para isso.
                  </li>
                )}
                {!byCode && <li>Por enquanto não enviamos e-mail, nem para confirmar o seu.</li>}
                <li>
                  Um cadastro que você não termina, com o e-mail e a senha embaralhada, é apagado em
                  menos de 24 horas.
                </li>
                <li>
                  Para evitar abuso, contamos por até 24 horas os cadastros e códigos de cada
                  endereço de rede e e-mail, e as senhas erradas. Essa contagem não vai para o banco
                  de dados.
                </li>
              </ul>
            </section>
          )}
          <section>
            <h2>O que fica guardado das mesas</h2>
            <p>
              O placar final, com quantas mãos cada um ganhou, e, nas mesas privadas, a resenha da
              noite: quem ganhou cada prêmio e as cartas abertas no fim das mãos que ela conta. Quem
              tem o link da mesa pode ver, com os apelidos usados nela.
            </p>
          </section>
          <section>
            <h2>Cookies</h2>
            <p>
              Um cookie mantém sua conta aberta neste navegador por 30 dias desde o último uso.
              Outro reconhece o convidado na mesa. Durante a entrada, um cookie guarda por pouco
              tempo em que etapa você está. Não há cookies de publicidade.
            </p>
          </section>
          <section>
            <h2>Por quanto tempo e como apagar</h2>
            <p>
              Os dados ficam enquanto a conta existir. Em <Link to="/wallet">Carteira</Link>,
              “Apagar conta” remove na hora o identificador, o e-mail, a senha e o apelido. Os
              movimentos de fichas e os resultados continuam no registro, sem ligação com você.
            </p>
          </section>
          <section>
            <h2>Contato</h2>
            <p>
              Dúvidas ou pedidos sobre seus dados:{' '}
              <a href={CONTACT_URL}>abra uma issue no GitHub</a>. O que você escreve lá é público:
              não inclua seu e-mail nem sua senha.
            </p>
          </section>
          <p>
            <Link to="/">Voltar ao Início</Link>
          </p>
        </div>
      </main>
    </div>
  )
}
