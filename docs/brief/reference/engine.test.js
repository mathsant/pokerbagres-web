const E = require('./engine.js'), A = require('assert');
const C = (s) => s.split(' ').map((x) => ({ r: { A: 14, K: 13, Q: 12, J: 11, T: 10 }[x[0]] || +x[0], s: x[1] }));
const d = (s) => E.describe(E.evaluate(C(s)));
A.equal(d('As Ks Qs Js Ts 2d 3c'), 'royal flush'); A.equal(d('As 2s 3s 4s 5s Kd Kc'), 'straight flush até 5');
A.equal(d('As 2d 3s 4s 5h Kd Kc'), 'sequência até 5'); A.equal(d('Ks 7h Kd 7c 2s Jh 4s'), 'dois pares, reis e setes');
A.equal(d('Ks Kh Kd 7c 7s 7h 4s'), 'full house, reis com setes'); A.equal(d('9s 9h 9d 9c 7s 7h 4s'), 'quadra de noves');
A(E.evaluate(C('Ah Ad 8c 8d 3s 3h Kc')) > E.evaluate(C('Ah Ad 8c 8d 3s 3h Qc')));
for (let t = 0; t < 3000; t++) { const c = E.newDeck().slice(0, 7), b = E.bestFive(c); A.equal(b.length, 5); A.equal(E.evaluate(b), E.evaluate(c)); }
// side pots: 0 short com a melhor mão, 1 segundo, 2 maior
{ const deck = [], h = new E.Hand([100, 300, 1000], 0, 25, 50);
  h.p[0].cards = C('As Ad'); h.p[1].cards = C('Ks Kd'); h.p[2].cards = C('2s 7d');
  while (h.actor() >= 0) { const i = h.actor(); h.act(i, h.legal(i).canRaise ? { t: 'raise', to: 1e6 } : { t: 'call' }); }
  h.board = C('3c 4c 9h Jh Qd'); const r = h.refund(); h.settle();
  A.deepEqual([0, 1, 2].map((i) => h.p[i].stack), [300, 400, 700]); }
// heads-up: dealer é o small e age primeiro; big tem opção
{ const h = new E.Hand([1000, null, 1000].map((x) => x || 0), 0, 25, 50); A.equal(h.sbSeat, 0); A.equal(h.actor(), 0); h.act(0, { t: 'call' }); A.equal(h.actor(), 2); h.act(2, { t: 'check' }); A.equal(h.actor(), -1); h.nextStreet(); A.equal(h.actor(), 2); }
// all-in curto não reabre
{ const h = new E.Hand([1000, 1000, 230, 1000], 0, 25, 50); A.equal(h.actor(), 3); h.act(3, { t: 'raise', to: 200 }); h.act(0, { t: 'call' }); h.act(1, { t: 'fold' }); h.act(2, { t: 'raise', to: 230 }); A.equal(h.actor(), 3); A.equal(h.legal(3).canRaise, false); }
const R = Math.random; let showdowns = 0;
function run(n, choose) { for (let t = 0; t < n; t++) {
  const k = 2 + Math.floor(R() * 5), st = [0, 0, 0, 0, 0, 0]; const seats = [0, 1, 2, 3, 4, 5].sort(() => R() - .5).slice(0, k); seats.forEach((s) => st[s] = 1 + Math.floor(R() * 4000));
  const sum = st.reduce((a, b) => a + b), h = new E.Hand(st, seats[0], 25, 50); let g = 0;
  for (;;) { A(g++ < 400); if (h.live().length < 2) break; const i = h.actor(); if (i >= 0) { h.act(i, choose(h, i)); continue; } if (h.street === 3) break; h.nextStreet(); }
  h.refund(); if (h.live().length > 1) { showdowns++; A.equal(h.board.length, 5); } h.settle();
  A.equal(h.order.reduce((a, i) => a + h.p[i].stack, 0), sum); h.order.forEach((i) => A(h.p[i].stack >= 0)); } }
run(60000, (h, i) => { const L = h.legal(i), r = R(); return r < .12 && L.toCall ? { t: 'fold' } : r < .4 && L.canRaise ? { t: 'raise', to: L.minTo + R() * (L.maxTo - L.minTo) * R() } : { t: L.toCall ? 'call' : 'check' }; });
const view = (h, i, level) => ({ hole: h.p[i].cards, board: h.board, opponents: h.live().length - 1, pot: h.pot(), bb: 50, raises: h.raises, stack: h.p[i].stack, bet: h.p[i].bet, cur: h.cur, legal: h.legal(i), level });
const net = { facil: 0, medio: 0, dificil: 0 }; let vpip = 0, N = 2500;
for (let t = 0; t < N; t++) { const lv = ['facil', 'medio', 'dificil', 'facil', 'medio', 'dificil'], h = new E.Hand([5000, 5000, 5000, 5000, 5000, 5000], t % 6, 25, 50); for (;;) { if (h.live().length < 2) break; const i = h.actor(); if (i >= 0) { h.act(i, E.decide(view(h, i, lv[i]))); continue; } if (h.street === 3) break; if (h.street === 0) vpip += h.live().length; h.nextStreet(); } h.refund(); h.settle(); lv.forEach((l, i) => net[l] += h.p[i].stack - 5000); }
console.log('ok', { showdowns, bbPer100: Object.fromEntries(Object.entries(net).map(([k, v]) => [k, +(v / 50 / (2 * N) * 100).toFixed(1)])), playersAtFlop: (vpip / N).toFixed(2) });
