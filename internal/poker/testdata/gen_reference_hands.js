// Generates reference_hands.json: 1,000 random hands played by the prototype
// engine (docs/brief/reference/engine.js), used by reference_test.go as an
// oracle. The engine is only run here, never ported.
//
// Usage (from the repository root):
//   node internal/poker/testdata/gen_reference_hands.js > internal/poker/testdata/reference_hands.json
//
// The output is deterministic: the same seed always gives the same file.

const path = require('path');
const E = require(path.join(__dirname, '..', '..', '..', 'docs', 'brief', 'reference', 'engine.js'));

const HANDS = 1000;
const SEATS = 9;
const SB = 25;
const BB = 50;

// mulberry32: small seeded PRNG so the file can be regenerated identically.
function rng(seed) {
  return () => {
    seed |= 0; seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
const R = rng(20261222);
const int = (n) => Math.floor(R() * n);

const RANKS = '23456789TJQKA';
const cardText = (c) => RANKS[c.r - 2] + c.s;

function shuffledDeck() {
  const d = [];
  for (const s of 'shdc') for (let r = 2; r <= 14; r++) d.push({ r, s });
  for (let i = d.length - 1; i > 0; i--) { const j = int(i + 1); [d[i], d[j]] = [d[j], d[i]]; }
  return d;
}

const hands = [];
for (let n = 0; n < HANDS; n++) {
  const stacks = new Array(SEATS).fill(0);
  const seats = [...Array(SEATS).keys()].sort(() => R() - 0.5);
  const players = 2 + int(SEATS - 1);
  for (const s of seats.slice(0, players)) stacks[s] = 1 + int(20000);
  const occupied = stacks.map((st, s) => (st > 0 ? s : -1)).filter((s) => s >= 0);
  const dealer = occupied[int(occupied.length)];

  const jsDeck = shuffledDeck();
  // engine.js draws with pop(), from the end; the Go engine draws from index 0.
  const goDeck = jsDeck.slice().reverse().map(cardText);

  const h = new E.Hand(stacks.slice(), dealer, SB, BB, jsDeck);
  const actions = [];
  for (let guard = 0; ; guard++) {
    if (guard > 500) throw new Error('hand did not finish');
    if (h.live().length < 2) break;
    const i = h.actor();
    if (i < 0) {
      if (h.street === 3) break;
      h.nextStreet();
      continue;
    }
    const L = h.legal(i), r = R();
    if (r < 0.12 && L.toCall > 0) {
      h.act(i, { t: 'fold' });
      actions.push({ seat: i, type: 'fold' });
    } else if (r < 0.4 && L.canRaise) {
      const to = Math.max(L.minTo, Math.min(L.maxTo, Math.floor(L.minTo + R() * (L.maxTo - L.minTo) * R())));
      const wasBet = h.cur === 0;
      h.act(i, { t: 'raise', to });
      if (to === L.maxTo) actions.push({ seat: i, type: 'all_in' });
      else actions.push({ seat: i, type: wasBet ? 'bet' : 'raise', amount: to });
    } else {
      const t = L.toCall > 0 ? 'call' : 'check';
      h.act(i, { t });
      actions.push({ seat: i, type: t });
    }
  }
  h.refund();
  const pots = h.settle().map((p) => p.amount);
  const finalStacks = stacks.map((st, s) => (h.p[s] ? h.p[s].stack : 0));
  hands.push({ stacks, dealer, smallBlind: SB, bigBlind: BB, deck: goDeck, actions, finalStacks, pots });
}

// One hand per line keeps the file small and diffs readable.
process.stdout.write('{"generatedBy":"docs/brief/reference/engine.js","hands":[\n' + hands.map((x) => JSON.stringify(x)).join(',\n') + '\n]}\n');
