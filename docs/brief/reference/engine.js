/* Motor de Texas Hold'em No-Limit: só regras, sem tela, rede ou relógio.
   Carta = { r: 2..14, s: 's' | 'h' | 'd' | 'c' }. Jogadores ficam em lugares fixos; lugar vazio = null. */
(function (root) {
  const SUITS = ['s', 'h', 'd', 'c'];

  function randInt(n) {
    const lim = Math.floor(4294967296 / n) * n, a = new Uint32Array(1);
    do root.crypto.getRandomValues(a); while (a[0] >= lim);
    return a[0] % n;
  }
  function newDeck() {
    const d = [];
    for (const s of SUITS) for (let r = 2; r <= 14; r++) d.push({ r, s });
    for (let i = d.length - 1; i > 0; i--) { const j = randInt(i + 1); [d[i], d[j]] = [d[j], d[i]]; }
    return d;
  }

  /* ---------- avaliação ---------- */
  const pack = (cat, k) => { let v = cat; for (let i = 0; i < 5; i++) v = v * 15 + (k[i] || 0); return v; };
  function straightHigh(mask) {
    if (mask & (1 << 14)) mask |= 2;
    for (let h = 14; h >= 5; h--) if (((mask >> (h - 4)) & 31) === 31) return h;
    return 0;
  }
  /* Melhor mão entre 2 e 7 cartas. Retorna número comparável; categoria = unpack(v).cat */
  function evaluate(cards) {
    const cnt = new Array(15).fill(0), bySuit = { s: 0, h: 0, d: 0, c: 0 }, n = { s: 0, h: 0, d: 0, c: 0 };
    let mask = 0;
    for (const c of cards) { cnt[c.r]++; mask |= 1 << c.r; bySuit[c.s] |= 1 << c.r; n[c.s]++; }
    let flush = 0;
    for (const s of SUITS) if (n[s] >= 5) flush = bySuit[s];
    if (flush) { const h = straightHigh(flush); if (h) return pack(8, [h]); }
    const four = [], three = [], two = [], ranks = [];
    for (let r = 14; r >= 2; r--) if (cnt[r]) {
      ranks.push(r);
      if (cnt[r] === 4) four.push(r); else if (cnt[r] === 3) three.push(r); else if (cnt[r] === 2) two.push(r);
    }
    const kick = (used, k) => ranks.filter((r) => !used.includes(r)).slice(0, k);
    if (four.length) return pack(7, [four[0], ...kick([four[0]], 1)]);
    if (three.length && (three.length > 1 || two.length)) return pack(6, [three[0], Math.max(three[1] || 0, two[0] || 0)]);
    if (flush) { const f = []; for (let r = 14; r >= 2 && f.length < 5; r--) if (flush & (1 << r)) f.push(r); return pack(5, f); }
    const st = straightHigh(mask);
    if (st) return pack(4, [st]);
    if (three.length) return pack(3, [three[0], ...kick([three[0]], 2)]);
    if (two.length > 1) return pack(2, [two[0], two[1], ...kick([two[0], two[1]], 1)]);
    if (two.length) return pack(1, [two[0], ...kick([two[0]], 3)]);
    return pack(0, ranks.slice(0, 5));
  }
  function unpack(v) { const k = []; for (let i = 0; i < 5; i++) { k.unshift(v % 15); v = Math.floor(v / 15); } return { cat: v, k }; }
  function bestFive(cards) {
    const target = evaluate(cards), n = cards.length;
    if (n <= 5) return cards.slice();
    for (let a = 0; a < n; a++) for (let b = a + 1; b < n; b++) for (let c = b + 1; c < n; c++)
      for (let d = c + 1; d < n; d++) for (let e = d + 1; e < n; e++) {
        const five = [cards[a], cards[b], cards[c], cards[d], cards[e]];
        if (evaluate(five) === target) return five;
      }
    return [];
  }
  const ONE = { 14: 'ás', 13: 'rei', 12: 'dama', 11: 'valete' };
  const MANY = { 14: 'ases', 13: 'reis', 12: 'damas', 11: 'valetes', 10: 'dez', 9: 'noves', 8: 'oitos', 7: 'setes', 6: 'seis', 5: 'cincos', 4: 'quatros', 3: 'três', 2: 'dois' };
  const one = (r) => ONE[r] || String(r), many = (r) => MANY[r];
  function describe(v) {
    const { cat, k } = unpack(v);
    return [
      () => 'carta alta, ' + one(k[0]), () => 'par de ' + many(k[0]), () => 'dois pares, ' + many(k[0]) + ' e ' + many(k[1]),
      () => 'trinca de ' + many(k[0]), () => 'sequência até ' + one(k[0]), () => 'flush, ' + one(k[0]) + ' alto',
      () => 'full house, ' + many(k[0]) + ' com ' + many(k[1]), () => 'quadra de ' + many(k[0]),
      () => k[0] === 14 ? 'royal flush' : 'straight flush até ' + one(k[0])
    ][cat]();
  }

  /* ---------- uma mão ---------- */
  class Hand {
    constructor(stacks, dealer, sb, bb, deck) {
      this.n = stacks.length; this.dealer = dealer; this.bb = bb; this.deck = deck || newDeck();
      this.board = []; this.street = 0; this.cur = bb; this.minRaise = bb; this.raises = 0;
      this.p = stacks.map((st) => st > 0 ? { stack: st, bet: 0, total: 0, folded: false, allin: false, acted: false, cards: [] } : null);
      this.order = [];
      for (let k = 1; k <= this.n; k++) { const j = (dealer + k) % this.n; if (this.p[j]) this.order.push(j); }
      const headsUp = this.order.length === 2;
      this.sbSeat = headsUp ? dealer : this.order[0];
      this.bbSeat = headsUp ? this.order[0] : this.order[1];
      this.pay(this.sbSeat, sb); this.pay(this.bbSeat, bb);
      for (let r = 0; r < 2; r++) for (const j of this.order) this.p[j].cards.push(this.deck.pop());
      this.last = this.bbSeat;
    }
    pay(i, amount) {
      const p = this.p[i], x = Math.min(amount, p.stack);
      p.stack -= x; p.bet += x; p.total += x;
      if (p.stack === 0) p.allin = true;
      return x;
    }
    live() { return this.order.filter((i) => !this.p[i].folded); }
    pot() { return this.order.reduce((a, i) => a + this.p[i].total, 0); }
    collected() { return this.pot() - this.order.reduce((a, i) => a + this.p[i].bet, 0); }
    /* Lugar de quem age agora, ou -1 se a rodada acabou */
    actor() {
      const live = this.live();
      if (live.length < 2) return -1;
      const able = live.filter((i) => !this.p[i].allin);
      for (let k = 1; k <= this.n; k++) {
        const j = (this.last + k) % this.n, p = this.p[j];
        if (!p || p.folded || p.allin) continue;
        if (p.bet < this.cur) return j;
        if (!p.acted && able.length > 1) return j;
      }
      return -1;
    }
    legal(i) {
      const p = this.p[i], toCall = Math.min(this.cur - p.bet, p.stack), maxTo = p.bet + p.stack;
      const others = this.live().some((j) => j !== i && !this.p[j].allin);
      const canRaise = !p.acted && maxTo > this.cur && others;
      return { toCall, canRaise, maxTo, minTo: Math.min(maxTo, this.cur + this.minRaise) };
    }
    act(i, a) {
      if (i !== this.actor()) throw new Error('fora da vez');
      const p = this.p[i], L = this.legal(i);
      if (a.t === 'fold') p.folded = true;
      else if (a.t === 'raise' && L.canRaise) {
        const to = Math.max(L.minTo, Math.min(L.maxTo, Math.floor(a.to))), inc = to - this.cur;
        this.pay(i, to - p.bet);
        /* all-in menor que o aumento mínimo não reabre a rodada para quem já agiu */
        if (inc >= this.minRaise) { this.minRaise = inc; for (const j of this.order) if (j !== i) this.p[j].acted = false; }
        this.cur = to; this.raises++;
      } else if (L.toCall > 0) { if (a.t === 'check') throw new Error('não pode passar'); this.pay(i, L.toCall); }
      p.acted = true; this.last = i;
    }
    /* Fecha a rodada e abre a próxima; retorna as cartas novas */
    nextStreet() {
      for (const i of this.order) { this.p[i].bet = 0; this.p[i].acted = false; }
      this.cur = 0; this.minRaise = this.bb; this.raises = 0; this.last = this.dealer; this.street++;
      this.deck.pop();
      const fresh = []; for (let k = this.street === 1 ? 3 : 1; k > 0; k--) fresh.push(this.deck.pop());
      this.board.push(...fresh);
      return fresh;
    }
    /* Devolve a parte não paga da maior aposta */
    refund() {
      const s = this.order.slice().sort((a, b) => this.p[b].total - this.p[a].total);
      const top = this.p[s[0]], extra = top.total - this.p[s[1]].total;
      if (extra > 0) { top.total -= extra; top.stack += extra; top.bet = Math.max(0, top.bet - extra); top.allin = false; return { seat: s[0], amount: extra }; }
      return null;
    }
    settle() {
      const live = this.live(), pots = [];
      if (live.length === 1) { const amount = this.pot(); this.p[live[0]].stack += amount; pots.push({ amount, winners: [live[0]], score: 0 }); return pots; }
      const score = {}; for (const i of live) score[i] = evaluate([...this.p[i].cards, ...this.board]);
      const levels = [...new Set(live.map((i) => this.p[i].total))].sort((a, b) => a - b);
      let prev = 0;
      for (const lv of levels) {
        let amount = 0;
        for (const i of this.order) amount += Math.min(this.p[i].total, lv) - Math.min(this.p[i].total, prev);
        prev = lv;
        const inPot = live.filter((i) => this.p[i].total >= lv), best = Math.max(...inPot.map((i) => score[i]));
        const winners = inPot.filter((i) => score[i] === best), share = Math.floor(amount / winners.length);
        let odd = amount - share * winners.length;
        for (const w of winners) { this.p[w].stack += share + (odd > 0 ? 1 : 0); if (odd > 0) odd--; }
        pots.push({ amount, winners, score: best });
      }
      return pots;
    }
  }

  /* ---------- bots: recebem só o que um jogador vê ---------- */
  function equity(hole, board, opponents, sims) {
    const seen = new Set([...hole, ...board].map((c) => c.r + c.s)), rest = [];
    for (const s of SUITS) for (let r = 2; r <= 14; r++) if (!seen.has(r + s)) rest.push({ r, s });
    const need = 5 - board.length; let won = 0;
    for (let t = 0; t < sims; t++) {
      for (let i = 0; i < need + opponents * 2; i++) { const j = i + Math.floor(Math.random() * (rest.length - i)); [rest[i], rest[j]] = [rest[j], rest[i]]; }
      const b = board.concat(rest.slice(0, need)), mine = evaluate(hole.concat(b));
      let ties = 1, lost = false;
      for (let o = 0; o < opponents && !lost; o++) {
        const v = evaluate([rest[need + o * 2], rest[need + o * 2 + 1], ...b]);
        if (v > mine) lost = true; else if (v === mine) ties++;
      }
      if (!lost) won += 1 / ties;
    }
    return won / sims;
  }
  const LEVEL = {
    facil: { sims: 40, noise: 0.16, slack: -0.09, bet: 0.4, bluff: 0.03, fear: 0, enter: 0.9 },
    medio: { sims: 140, noise: 0.06, slack: 0, bet: 0.6, bluff: 0.05, fear: 0.06, enter: 1.1 },
    dificil: { sims: 320, noise: 0.02, slack: 0.03, bet: 0.85, bluff: 0.06, fear: 0.16, enter: 1.25 }
  };
  /* view: { hole, board, opponents, pot, bb, raises, stack, bet, cur, legal, level } */
  function decide(view) {
    const { hole, board, opponents, pot, bb, legal, cur } = view, P = LEVEL[view.level] || LEVEL.medio, rnd = Math.random;
    let eq = equity(hole, board, opponents, P.sims) + (rnd() - 0.5) * 2 * P.noise;
    const fair = 1 / (opponents + 1), pre = board.length === 0;
    if (legal.toCall > bb) eq -= P.fear * Math.min(1, legal.toCall / Math.max(1, pot - legal.toCall));
    const step = (x) => Math.round(x / 25) * 25;
    const size = () => pre && view.raises === 0 ? step(bb * (2.5 + rnd())) : step(cur + (pot + legal.toCall) * (0.45 + rnd() * 0.4));
    const raise = () => ({ t: 'raise', to: Math.max(legal.minTo, Math.min(legal.maxTo, size())) });
    const strong = eq > Math.max(pre ? fair * 1.35 : 0.56, fair * 1.35), monster = eq > 0.8;
    if (legal.toCall === 0) {
      if (legal.canRaise && ((strong && rnd() < P.bet) || rnd() < P.bluff)) return raise();
      return { t: 'check' };
    }
    const odds = legal.toCall / (pot + legal.toCall), heavy = legal.toCall > view.stack * 0.4;
    if (legal.canRaise && view.raises < 3 && !heavy && strong && eq > odds + 0.16 && rnd() < P.bet * (view.raises ? 0.4 : 0.8)) return raise();
    if (legal.canRaise && monster && rnd() < P.bet) return raise();
    if (eq > odds + P.slack + (heavy ? 0.1 : 0)) return { t: 'call' };
    if (pre && legal.toCall <= bb && eq > fair * P.enter) return { t: 'call' };
    return { t: 'fold' };
  }

  const api = { Hand, evaluate, unpack, describe, bestFive, decide, equity, newDeck, one, many };
  root.PokerEngine = api;
  if (typeof module !== 'undefined') module.exports = api;
})(typeof globalThis !== 'undefined' ? globalThis : window);
