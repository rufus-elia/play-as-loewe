'use strict';
const token = location.hash.slice(1), $ = id => document.getElementById(id);
const el = (tag, props = {}, ...kids) => { const n = Object.assign(document.createElement(tag), props); n.append(...kids); return n; };
let S = {}, busy = false;

let toastTimer;
function toast(msg, bad) {
  const t = $('toast'); t.textContent = msg; t.className = 'show' + (bad ? ' bad' : '');
  if (t.matches(':popover-open')) t.hidePopover(); t.showPopover(); // keeps it above an open window
  clearTimeout(toastTimer); toastTimer = setTimeout(() => t.className = bad ? 'bad' : '', bad ? 9000 : 5000);
}
async function call(path, body) {
  let r, j;
  try {
    r = await fetch(path, { method: body === undefined ? 'GET' : 'POST', headers: { 'X-Token': token }, body: body === undefined ? undefined : JSON.stringify(body) });
    j = await r.json();
  } catch { toast('The app has closed. Start it again.', true); return null; }
  if (!r.ok) { toast(j.error, true); return null; }
  return j;
}

// Shows a question with one button per answer. Resolves to the answer's value, or '' if closed.
function ask(title, text, answers) {
  const d = $('confirm'); d.querySelector('h2').textContent = title; d.querySelector('p').textContent = text;
  d.querySelector('.actions').replaceChildren(...answers.map(([value, label, primary]) => el('button', { textContent: label, className: primary ? 'primary' : '', onclick: () => d.close(value) })));
  d.returnValue = ''; d.showModal(); d.querySelector('.primary')?.focus();
  return new Promise(res => { d.onclose = () => res(d.returnValue); });
}

const saves = n => n === 1 ? '1 save' : `${n} saves`;
const menuWorks = () => S.menu?.on && S.menu.fits && !S.menu.taken;
const there = () => S.mod === 'in', joining = () => S.people.filter(p => p.joins);
const both = list => list.map(p => p.name).join(', ').replace(/, ([^,]*)$/, ' and $1'), nameOf = id => S.people.find(p => p.id === id).name, she = p => ['luciola', 'renne', 'shizuna'].includes(p.id);
// The games that some of them are made from.
const GAMES = { sequel: ['The 2nd Chapter', 'Trails in the Sky 2nd Chapter'], horizon: ['Trails beyond the Horizon', 'Trails beyond the Horizon'] };
const has = game => game === 'sequel' ? S.sequel.found : S.horizon;
const ACTIONS = {
  add: ['Add to game', () => act('add', {}, () => `${both(joining())} ${joining().length > 1 ? 'are' : 'is'} in your game. Start it and load a save.`)],
  update: ['Update', () => act('add', {}, () => 'Up to date. Start the game, load a save and change maps.')],
  remove: ['Remove from game', remove],
};
async function act(what, body, done) {
  if (busy) return;
  busy = true; paintButtons();
  const j = await call('/api/' + what, body); busy = false;
  if (j) { take(j); toast(done()); } else { paintButtons(); refresh(); }
}
// Turning someone off or on. In the game, that takes effect the next time the player changes maps.
function choose(id, joins) {
  const who = S.people.filter(p => p.id === id ? joins : p.joins).map(p => p.id);
  const before = joining().map(p => p.id); // without one of the other games, everyone from there leaves at once
  act('who', { who }, () => {
    const gone = S.people.filter(p => !p.joins && before.includes(p.id)), many = gone.length > 1;
    return joins ? `${nameOf(id)} ${there() ? 'joins the next time you change maps' : 'will join'}.` : `${both(gone)} ${there() ? `${many ? 'leave' : 'leaves'} the next time you change maps` : many ? 'stay out' : 'stays out'}.`;
  });
}
// Loewe as he is in the 1st or in the 2nd Chapter. The game reads that when it starts.
function version(on) {
  act('sequel', { on }, () => ($('version').focus(), there()) ? `Applied. Start the game to see Loewe ${on ? 'in his coat' : 'in his uniform'}.` : `Loewe comes as he is in the ${on ? '2nd' : '1st'} Chapter.`);
}
async function remove() {
  const j = await call('/api/state'); if (!j) return; take(j);
  if (!S.savesPath && await ask('Check your saves first?', 'The app could not find your saves. If someone from here is in the party in one of them, that save can crash the game afterwards.', [['', 'Cancel'], ['go', 'Remove anyway'], ['set', 'Set saves folder', 1]]).then(a => (a === 'set' && $('settingsBtn').click(), a !== 'go'))) return;
  if (S.saves.length) {
    const leaving = !joining().length, them = both(S.people.filter(p => S.saves.some(s => s.party.includes(p.id) || s.gear.includes(p.id))));
    const a = await ask(them ? `${them} ${them.includes(' and ') ? 'are' : 'is'} still in ${saves(S.saves.length)}` : `Someone of your party sits out in ${saves(S.saves.length)}`, leaving
      ? 'Loading one of them can crash the game once this is removed. If you still need one later, add this again first.'
      : 'Loading one of them can crash the game once this is removed. Let them leave first: they step out of the party and give your gear and quartz back.',
      leaving ? [['', 'Cancel', 1], ['now', 'Remove now']] : [['', 'Cancel'], ['now', 'Remove now'], ['leave', 'Let them leave first', 1]]);
    if (a === 'leave') return act('who', { who: [] }, () => 'They leave the next time you change maps.');
    if (a !== 'now') return;
  }
  act('remove', {}, () => 'Your game is back to normal.');
}

// What the window says, and which buttons it offers, the first one highlighted.
function story() {
  const { mod, stale, problem } = S, who = both(joining()), many = joining().length > 1;
  if (mod === 'taken') return ['Another mod is in the way', 'The file this app needs to add is already there, and it belongs to another mod. Settings shows which file. Remove that mod first.', []];
  // What needs another game, and how to do without it.
  const needing = game => joining().filter(p => p.from === game), old = "open Loewe below and switch his 2nd Chapter version off";
  const gone = Object.keys(GAMES).filter(g => !has(g) && (needing(g).length || g === 'sequel' && S.sequel.on));
  if (gone.length) {
    const guests = gone.flatMap(needing), coat = S.sequel.on && gone.includes('sequel'), all = [...guests, ...coat ? [{ name: "Loewe's coat and new crafts" }] : []];
    const without = guests.length ? `switch ${both(guests)} off${coat ? ', and Loewe goes back to his 1st Chapter version too' : ''}` : old;
    return [`${gone.map(g => GAMES[g][0]).join(' and ')} ${gone.length > 1 ? 'are' : 'is'} missing`, `${both(all)} ${all.length > 1 || coat ? 'come' : 'comes'} from your copy of ${gone.map(g => GAMES[g][1]).join(' and ')}. ${there() ? "What is in your game keeps working, but the app can't update it. " : ''}Install ${gone.length > 1 ? 'them' : 'it'} again, or ${without}.`, there() ? ['remove'] : []];
  }
  const guests = joining().filter(p => p.from), drop = [guests.length && `switch ${both(guests)} off`, S.sequel.on && old].filter(Boolean).join(' and ');
  if (problem) return ["This doesn't fit your version of the game", `${problem} Nothing was changed. Look for a newer version of this app${drop && `, or ${drop}`}.`, there() ? ['remove'] : []];
  if (stale) return ['Your game needs an update', 'Your game files or this app changed since you added this. Update it before you play on, so the game uses the newest files.', ['update', 'remove']];
  if (mod === 'out') return ['Choose who comes along', "They join Estelle's party at her level the first time you change maps. When the party is full, they step out and come back later, unless you let someone of your own party sit out. " + (menuWorks() ? 'In the game, press F1 to pick among them.' : 'In the game, the Party List in your bag lets you pick among them.'), ['add']];
  if (who) return [`${who} ${many ? 'are' : 'is'} in your game`, `${many ? 'They join' : she(joining()[0]) ? 'She joins' : 'He joins'} the next time you change maps, at the level Estelle has then. Save in a new slot, so you always have one without ${many ? 'them' : she(joining()[0]) ? 'her' : 'him'}. ${menuWorks() ? 'In the game, F1 opens a menu for the party, their stats and skills.' : 'To change who is with you while you play, use the Party List in your bag.'}`, ['remove']];
  return S.saves.length
    ? ['Everyone is leaving', 'Load each save below, change maps and save over it. Then come back here.', ['remove']]
    : ['Everyone has left your saves', 'None of your saves need this anymore.', ['remove']];
}
let shown = '';
function paintButtons() {
  for (const b of $('actions').children) b.disabled = busy || S.running || b.dataset.what === 'add' && !joining().length;
  $('menu').disabled = busy || there() && S.running || !S.menu?.fits || S.menu.taken;
  const cant = b => b.id === 'version' ? !S.sequel.found && !S.sequel.on : S.people.some(p => p.id === b.dataset.who && p.from && !has(p.from) && !p.joins);
  for (const b of document.querySelectorAll('.switch:not(#menu)')) b.disabled = busy || there() && S.running || S.mod === 'taken' || cant(b);
}

const inSave = s => [s.party.length && `${both(S.people.filter(p => s.party.includes(p.id)))} in the party.`, s.gear.length && `${both(S.people.filter(p => s.gear.includes(p.id)))} ${s.gear.length > 1 ? 'have' : 'has'} your gear or quartz.`, s.aside && 'Someone of your own party sits out.'].filter(Boolean).join(' ');
const day = s => new Date(s.time).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
function row(s) {
  const img = el('img', { src: `/shot?slot=${s.slot}&t=${token}&v=${s.stamp}`, alt: '', loading: 'lazy', onerror: () => img.replaceWith(el('i')) });
  return el('li', {}, img, el('div', {}, el('b', { textContent: s.place || s.title || s.slot }),
    el('small', { textContent: s.place ? s.title : '' }),
    el('small', { textContent: `${day(s)}, ${s.time.slice(11, 16)}. ${inSave(s)}` })));
}

// ---------- their stats and crafts: the numbers in the window, by craft and field, until they are applied
const CRAFTS = {
  'loewe.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of his level and gear. They count in every save.'],
  'richard.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of his level and gear. They count in every save.'],
  'walter.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of his level and gear. They count in every save.'],
  'mueller.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of his level and gear. They count in every save.'],
  'bleublanc.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of his level and gear. They count in every save.'],
  'shizuna.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of her level and gear. They count in every save.'],
  'yun.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of his level and gear. They count in every save.'],
  'renne.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of her level and gear. They count in every save.'],
  'luciola.stats': ['Bonus stats', 'Extra HP, STR and so on, on top of her level and gear. They count in every save.'],
  62: ['Basic attack', 'His normal attack with the sword. Costs nothing.'],
  11701: ['Smashing Sword', 'Hits an enemy and those around it, and lowers their STR and DEF.'],
  11702: ['Zero Storm', 'Hits everyone in a long line. Interrupts casting, delays their next turn and removes their buffs.'],
  11703: ['Anti-Sept Zero', 'Stops one enemy from casting, and lowers its ATS and ADF.'],
  11704: ['Body-Split', 'Makes a double with his stats. It fights on its own until one of the two falls. He can only have one.'],
  11705: ['Demon Flames', 'Hits a wide circle. Burns enemies, stuns them hard and steals their turn bonus. Works as an S-Break too.'],
  11706: ['Regulus Raid', 'Hits an enemy and those around it twice, first with ATS and then with STR. Lowers their ATS, ADF, SPD, STR and DEF.'],
  11707: ['Dead Emperor Sword', 'Hits a very wide circle, with ATS instead of STR. Freezes enemies, stuns them hard and steals their turn bonus. Works as an S-Break too.'],
  'richard.62': ['Basic attack', 'His normal attack with the sword. Costs nothing.'],
  10801: ['Luminous Ring', 'Hits an enemy and those around it, and interrupts casting.'],
  10802: ['Luminous Ogre', 'Hits one enemy, and lowers all its stats.'],
  10803: ['Luminous Divider', 'Hits an enemy and those close to it, and delays their next turn.'],
  'walter.62': ['Basic attack', 'Three punches. Costs nothing.'],
  12001: ['Infinity Combo', 'A storm of blows against one enemy, which delays its next turn.'],
  12002: ['Laser Bullet', 'Kicks that hit everyone in a long line, with ATS instead of STR. Stops them from casting and lowers their STR.'],
  12003: ['Sonic Shot', 'Punches that hit everyone in a long line, with ATS instead of STR. Interrupts casting and lowers their DEF.'],
  12004: ['Zero Impact', 'One blow from close up that stuns an enemy hard and removes its buffs.'],
  12005: ['Ultimate Blow', 'Hits a wide circle, stuns enemies hard and steals their turn bonus. Works as an S-Break too.'],
  'luciola.62': ['Basic attack', 'Two waves from her fans that hit from a distance. Costs nothing.'],
  12201: ['Shadow Replication', 'Makes a copy with her stats. It fights on its own until one of the two falls. She can only have one.'],
  12202: ['Firestorm', 'A storm of fire that hits everyone in a long line and burns them.'],
  12203: ['Tempest Dance', 'Draws in an enemy and those around it, hits them and interrupts casting.'],
  12204: ['Dreaming Bell Toll', 'No damage. Lowers all stats of every enemy, and can put them to sleep and confuse them.'],
  12205: ['Hellfire', 'A giant of fire in her own image hits a wide circle. Burns enemies, puts them to sleep and steals their turn bonus. Works as an S-Break too.'],
  'mueller.62': ['Basic attack', 'One heavy swing with the greatsword. Costs nothing.'],
  12301: ['Hound Gale', 'Three wide slashes that hit an enemy and those around it. Raises his own STR and DEF.'],
  12302: ['Blade Dancer', 'A flurry that hits an enemy and those close to it, and delays their next turn. Raises his own ADF and SPD.'],
  12303: ['Mirage Edge', 'A thrown dagger that hits a wide circle, interrupts casting and stops enemies from casting.'],
  12304: ['Ragna Bind', 'Lightning and one enormous blow against one enemy. Seals its crafts and takes some of its CP.'],
  12305: ['Righteous Witness', 'Hits a wide circle. Interrupts casting, removes buffs and steals their turn bonus. Works as an S-Break too.'],
  'renne.62': ['Basic attack', 'One wide swing with the scythe. Costs nothing.'],
  12401: ['Blood Circle', 'A dance that hits a wide circle, with ATS instead of STR. Removes buffs, and can defeat enemies at once.'],
  12402: ['Calamity Throw', 'The scythe flies through everyone in a long line. Lowers their SPD, and can defeat them at once.'],
  12403: ['Rennede', 'Hits a wide circle, with ATS instead of STR. Delays enemies, steals their turn bonus and can defeat them at once. Works as an S-Break too.'],
  'bleublanc.62': ['Basic attack', 'A thrown knife that hits from a distance. Costs nothing.'],
  12501: ['Magic Knife', 'Knives from nowhere hit one enemy and delay its next turn.'],
  12502: ['Shadow Cast', 'Makes a copy with his stats. It fights on its own until one of the two falls. He can only have one.'],
  12503: ['Wild Card', 'Cards hit an enemy and those close to it, with ATS instead of STR. Can petrify, freeze and blind them.'],
  12504: ['Abracadabra', 'No damage. Swells up one enemy, which interrupts casting, delays its next turn and lowers its SPD and MOV a lot.'],
  12505: ['Magic-A-Pom', 'No damage. Can seal the crafts and arts of an enemy and those around it. Lowers their STR and ATS.'],
  12506: ['Akashic Rain', 'Rain of light that hits every enemy, with ATS instead of STR. Interrupts casting, and can seal crafts and arts.'],
  12507: ['Death Magic', 'One enormous blow against one enemy. Confuses it, lowers all its stats and steals its turn bonus. Works as an S-Break too.'],
  'shizuna.62': ['Basic attack', 'One quick cut with her sword. Costs nothing.'],
  12601: ['Duality', 'Together with a shadow of herself, cuts through everyone in a long line. Removes buffs and delays their next turn.'],
  12602: ['Raging Blizzard', 'A cut wrapped in a blizzard that hits an enemy and those close to it. Can freeze them.'],
  12603: ['Ninety-Nine Gales', 'Countless cuts that hit a wide circle.'],
  12604: ['Oni-Kagura', 'A dance with a blade of blue fire against one enemy. Lowers all its stats.'],
  12605: ['Spirit Unification', 'No damage. All her other crafts are replaced with stronger ones for as many turns as the STR up lasts, and her STR, SPD and MOV rise. She can use it again when it is over.'],
  12606: ['Zeroth Gleam', 'One draw that hits every enemy. Delays them and steals their turn bonus. Works as an S-Break too.'],
  12607: ['Deep Duality', 'Duality during Spirit Unification.'],
  12608: ['Deep Raging Blizzard', 'Raging Blizzard during Spirit Unification. Always freezes, unless an enemy resists it.'],
  12609: ['Hundred-Demon Gales', 'Ninety-Nine Gales during Spirit Unification.'],
  12610: ['Shiki-Kagura', 'Oni-Kagura during Spirit Unification. Lowers all stats twice as much.'],
  12611: ['Nilmoon Gleam', 'Zeroth Gleam during Spirit Unification. Works as an S-Break too.'],
  'yun.62': ['Basic attack', 'One draw of his sword that ends in a storm of cuts. Costs nothing.'],
  12701: ['Kunai', 'Thrown knives that hit everyone in a long line. Interrupts casting.'],
  12702: ['Three Wise Monkeys', 'Three cuts that hit everyone in a long line. Can stop them from casting, blind and confuse them.'],
  12703: ['Scattered Clouds', 'A short walk that hits every enemy, and delays their next turn.'],
  12704: ['Black Tachi: Flamebinder', 'A black blade and a dragon of fire against one enemy. Burns it and steals its turn bonus. Works as an S-Break too.'],
  10804: ['Afterglow Smasher', 'One enormous blow against one enemy. It never misses. Works as an S-Break too.'],
};
const ABOUT = {
  loewe: "Only he can use his sword, Kernviter, which has the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
  walter: "He is only in the 2nd Chapter, so the app makes him from your copy of it. Only he can use his gloves, the Hungry Wolf, which have the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
  luciola: "She is only in the 2nd Chapter, so the app makes her from your copy of it. Only she can use her fans, the Firefly Fans, which have the stats of Joshua's best weapon. Her orbment is one line, and every slot takes any quartz.",
  mueller: "He can only fight in the 2nd Chapter, so the app takes his moves from your copy of it. Only he can use his sword, the Imperial Greatsword, which has the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
  renne: "She is only in the 2nd Chapter, so the app makes her from your copy of it. Only she can use her scythe, the Angel's Scythe, which has the stats of Joshua's best weapon. Her orbment is one line, and every slot takes any quartz.",
  bleublanc: "He is only in the 2nd Chapter, so the app makes him from your copy of it. Only he can use his cane, the Phantom Cane, which has the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
  shizuna: "She is only in Trails beyond the Horizon, so the app makes her from your copy of it. Only she can use her sword, the Moonlit Tachi, which has the stats of Joshua's best weapon. Her orbment is one line, and every slot takes any quartz.",
  yun: "He is only in Trails beyond the Horizon, so the app makes him from your copy of it. Only he can use his sword, the Nameless Tachi, which has the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
  richard: "Only he can use his sword, the Luminous Blade, which has the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
};
const S_CRAFTS = ['11705', '11707', '10804', '12005', '12205', '12305', '12403', '12507', '12606', '12611', '12704'], LETTERS = { D: 100, C: 150, B: 200, A: 250, S: 300, SS: 350 }, TIERS = ['', '15%', '30%', '45%'];
let vals = {}, opened = null;
const unfolded = new Set(); // the people whose stats and crafts are shown
const inGame = c => Object.fromEntries(c.fields.map(f => [f.key, f.value]));
const edited = c => c.fields.some(f => vals[c.id][f.key] !== f.orig);
const every = () => (S.people ?? []).flatMap(p => [p.stats, ...p.crafts]);
const all = () => every().filter(c => !c.later || S.sequel.on); // what the window shows
const pending = (list = all()) => list.filter(c => vals[c.id] && c.fields.some(f => vals[c.id][f.key] !== f.value));

function slider({ f, get, set, label, max, step = 1, unit = '', note, marks, show, plain }) {
  const id = 'f' + Math.random().toString(36).slice(2), min = f.kind === 'tier' ? 1 : 0, at = v => Math.min(1, (v - min) / (max - min));
  const range = el('input', { type: 'range', id, min, max, step }), was = el('span', { className: 'was' }), text = el('p', { className: 'note' }), box = el('div', { className: 'field' });
  const num = show ? el('span', { className: 'tier' }) : el('input', { type: 'number', min, max: LIMITS[f.kind], step: 1, required: true, ariaLabel: label });
  was.style.setProperty('--o', at(f.orig));
  if (marks) box.append(el('div', { className: 'marks', ariaHidden: 'true' }, ...Object.entries(marks).map(([t, p]) => { const i = el('i', { textContent: t }); i.style.setProperty('--p', at(p)); return i; })));
  box.append(el('label', { htmlFor: id, textContent: label }), el('div', { className: 'track' }, was, range), num, text);
  const paint = skip => {
    const v = get(), changed = v !== f.orig;
    if (range !== skip) range.value = v;
    range.style.setProperty('--v', at(v)); was.hidden = !changed || plain;
    if (show) { num.textContent = show(v); range.setAttribute('aria-valuetext', show(v)); } else if (num !== skip) num.value = v;
    const parts = [note?.(v, f), changed && !plain && `Original: ${show ? show(f.orig) : f.orig + unit}`].filter(Boolean);
    text.textContent = parts.join('. '); text.hidden = !parts.length; box.classList.toggle('changed', changed);
  };
  const apply = (n, skip) => { set(n); paint(skip); paintChanges(); };
  range.oninput = () => apply(+range.value, range);
  if (!show) { num.oninput = () => { if (num.validity.valid) apply(+num.value, num); }; num.onblur = () => paint(); }
  paint();
  return box;
}
// The highest number each kind takes. The app checks the same limits.
const LIMITS = { power: 99999, cost: 200, recovery: 9999, stun: 99999, chance: 999, turns: 99, delay: 999, cp: 200, hp: 99999, stat: 9999, speed: 999, acc: 999, crt: 999, eva: 999, aev: 999 };
const RESISTED = /down$|^(Freeze|Petrify|Sleep|Burn|Seal|Mute|Blind|Confuse|Deathblow)$/; // what enemies can resist in part
const isStats = c => c.id.endsWith('.stats');
function numbers(c) {
  const v = vals[c.id], basic = el('div'), groups = el('div', { className: 'groups' }), S_ = S_CRAFTS.includes(c.id);
  const kinds = {
    power: { label: 'Power', max: 500, step: 5, marks: LETTERS, note: () => c.id === '11706' ? 'For each of the two hits' : '' },
    cost: { label: S_ ? 'CP needed' : 'CP cost', max: 200, step: 5, note: () => S_ ? 'Always uses up all CP' : '' },
    recovery: { label: 'Recovery time', max: 200, step: 5, note: () => c.id === '11704' ? "The double's own attacks stay as they are" : ['12201', '12502'].includes(c.id) ? "The copy's own attacks stay as they are" : '' },
    stun: { label: 'Stun', max: 500, step: 10 },
    chance: { label: 'Chance', max: 500, step: 5, unit: '%', note: (n, f) => n > 100 && RESISTED.test(f.name) ? 'Above 100% helps against enemies that resist it' : '' },
    turns: { label: 'Turns', max: 10, note: n => n ? '' : "Uses the game's default" },
    delay: { label: 'Amount', max: 150, step: 5 }, cp: { label: 'Amount', max: 200, step: 5 },
    hp: { max: 10000, step: 100 }, stat: { max: 3000, step: 10 }, speed: { max: 300, step: 5, note: n => n ? 'Twice the SPD is half the wait' : '' }, acc: { max: 200, step: 5 },
    crt: { max: 100, step: 5, unit: '%', note: n => n ? 'Chance of critical hits' : '' }, eva: { max: 200, step: 5 }, aev: { max: 100, step: 5, unit: '%', note: n => n ? 'Chance to dodge arts' : '' },
    tier: { label: 'Strength', max: 3 },
  };
  if (isStats(c)) for (const part of [c.fields.slice(0, 5), c.fields.slice(5)])
    groups.append(el('section', {}, ...part.map(f => slider({ ...kinds[f.kind], f, plain: true, label: f.key, get: () => v[f.key], set: n => v[f.key] = n }))));
  else for (const f of c.fields) {
    const alone = c.fields.filter(x => f.name && x.name === f.name).length === 1, k = { ...kinds[f.kind] };
    if (f.kind === 'tier') k.show = n => `${(f.name.endsWith(' up') ? '↑' : '↓').repeat(n)} ${f.name.startsWith('MOV') ? 2 * n : TIERS[n]}`;
    let box = basic;
    if (f.name && !alone) {
      box = [...groups.children].find(g => g.dataset.name === f.name);
      if (!box) { box = el('section', {}, el('h4', { textContent: f.name })); box.dataset.name = f.name; groups.append(box); }
    }
    box.append(slider({ ...k, f, label: alone ? `${f.name} ${k.label.toLowerCase()}` : k.label, get: () => v[f.key], set: n => v[f.key] = n }));
  }
  const reset = el('button', { textContent: isStats(c) ? 'Remove bonuses' : 'Back to original', className: 'reset', onclick: () => { for (const f of c.fields) v[f.key] = f.orig; renderPeople(); $('people').querySelector(`[data-id="${c.id}"] > button`).focus(); } });
  return el('div', { className: 'numbers' }, basic, groups, reset);
}
function craftBox(c) {
  const open = opened === c.id, [name, text] = CRAFTS[c.id];
  const head = el('button', { onclick: () => { opened = open ? null : c.id; renderPeople(); $('people').querySelector(`[data-id="${c.id}"] > button`).focus(); } },
    el('span', {}, el('b', { textContent: name }), el('small')), el('span', { textContent: text }));
  head.setAttribute('aria-expanded', open);
  const box = el('div', { className: 'craft' }, head); box.dataset.id = c.id;
  if (open) box.append(numbers(c));
  return box;
}
function versionBox() {
  const { on, found } = S.sequel, sw = el('button', { id: 'version', className: 'switch', role: 'switch', onclick: () => version(!S.sequel.on) }, el('i'), el('span', { textContent: '2nd Chapter version' }));
  sw.setAttribute('aria-checked', on); sw.setAttribute('aria-describedby', 'versionText');
  return el('div', { className: 'version' }, sw, el('p', { id: 'versionText', textContent: found || on
    ? 'His coat, new moves for three crafts, and two new crafts. Made from your copy of Trails in the Sky 2nd Chapter.'
    : 'His coat and new crafts. You need Trails in the Sky 2nd Chapter on this PC for it.' }));
}
const shownOf = p => [p.stats, ...p.crafts].filter(c => all().includes(c));
// One person: a row with the name, which opens to show the stats and crafts.
function personBox(p) {
  const open = unfolded.has(p.id), id = `${p.id}Box`;
  const head = el('button', { onclick: () => { open ? unfolded.delete(p.id) : unfolded.add(p.id); renderPeople(); $('people').querySelector(`[data-person=${p.id}] button`).focus(); } }, el('b', { textContent: p.name }), el('span'));
  head.setAttribute('aria-expanded', open); if (open) head.setAttribute('aria-controls', id);
  const box = el('section', { className: open ? 'person open' : 'person' }, el('h3', {}, head)); box.dataset.person = p.id;
  if (open) box.append(el('div', { id, className: 'body' }, el('p', { textContent: ABOUT[p.id] }), ...(p.id === 'loewe' ? [versionBox()] : []), el('div', { className: 'crafts' }, ...shownOf(p).map(craftBox))));
  return box;
}
function renderPeople() {
  $('people').replaceChildren(...S.people.map(personBox));
  paintPeople(); paintChanges();
}
function paintPeople() {
  if (!$('who').children.length) $('who').replaceChildren(...S.people.map(p => {
    const sw = el('button', { className: 'switch', role: 'switch', onclick: () => choose(p.id, !S.people.find(x => x.id === p.id).joins) }, el('i'), el('span', { textContent: p.name }));
    sw.dataset.who = p.id; return sw;
  }));
  for (const p of S.people) {
    const sw = $('who').querySelector(`[data-who=${p.id}]`); sw.setAttribute('aria-checked', p.joins);
    $('sword-' + p.id).setAttribute('class', p.joins ? there() && !S.stale ? 'in' : 'soon' : '');
  }
  const out = Object.keys(GAMES).filter(g => !has(g) && S.people.some(p => p.from === g && !p.joins));
  $('needs').hidden = !out.length;
  $('needs').textContent = out.map(g => { const who = S.people.filter(p => p.from === g), many = who.length > 1; return `${both(who)} ${many ? 'are' : 'is'} made from ${GAMES[g][1]}. You need that game on this PC for ${many ? 'them' : she(who[0]) ? 'her' : 'him'}.`; }).join(' ');
  paintButtons();
}
// What changes while a slider moves: the line under each name, and the bar at the bottom.
function paintChanges() {
  for (const p of S.people ?? []) {
    const n = shownOf(p).filter(edited).length, box = $('people').querySelector(`[data-person=${p.id}]`); if (!box) continue;
    box.querySelector('h3 span').textContent = `Bonus stats and ${shownOf(p).length - 1} skills` + (n ? `, ${n} edited` : '');
    box.classList.toggle('edited', n > 0);
  }
  for (const c of all()) {
    const box = $('people').querySelector(`[data-id="${c.id}"]`); if (!box) continue; // its person is closed
    const raised = isStats(c) && Object.values(vals[c.id]).filter(Boolean).length;
    box.querySelector('small').textContent = isStats(c) ? raised ? `${raised} raised` : 'None yet' : (S_CRAFTS.includes(c.id) ? 'S-Craft, ' : '') + `${vals[c.id].cost ?? 'No'} CP${edited(c) ? ', edited' : ''}`;
    const reset = box.querySelector('.reset'); if (reset) reset.hidden = !edited(c);
  }
  const n = pending().length;
  $('changes').hidden = !n || !S.gamePath;
  $('changesText').textContent = !there() ? 'Your changes are not saved yet. They go into the game when you add this.' : 'Your changes are not in the game yet.' + (S.running ? ' Close the game to apply them.' : '');
  $('applyBtn').textContent = there() ? 'Apply to game' : 'Save'; $('applyBtn').disabled = busy || there() && S.running;
  window.onbeforeunload = n ? e => e.preventDefault() : null;
}
$('discardBtn').onclick = () => { for (const c of every()) vals[c.id] = inGame(c); renderPeople(); };
$('applyBtn').onclick = async () => {
  if (busy) return;
  busy = true; paintButtons(); paintChanges();
  const j = await call('/api/crafts', { crafts: vals }); busy = false;
  if (j) { take(j); toast(there() ? 'Applied. Start the game to use them.' : 'Saved.'); } else { paintButtons(); paintChanges(); refresh(); }
};

function take(state) {
  const mine = new Set(pending(every()).map(c => c.id)), before = JSON.stringify([all(), S.sequel]); // what was changed here and not applied yet stays
  S = state;
  for (const c of every()) if (!mine.has(c.id) || !vals[c.id]) vals[c.id] = inGame(c);
  const now = JSON.stringify([all(), S.sequel]);
  if (now !== before) renderPeople(); else { paintPeople(); paintChanges(); }
  $('reading').hidden = true; $('findGame').hidden = !!S.gamePath; $('main').hidden = !S.gamePath;
  $('notice').hidden = !S.running || !S.gamePath; $('notice').textContent = 'The game is open. Close it before you change anything here.';
  const [headline, text, actions] = story();
  $('headline').textContent = headline; $('text').textContent = text;
  const key = actions.join();
  if (key !== shown) {
    shown = key;
    $('actions').replaceChildren(...actions.map((k, i) => { const b = el('button', { textContent: ACTIONS[k][0], className: i || k === 'remove' ? '' : 'primary', onclick: ACTIONS[k][1] }); b.dataset.what = k; return b; }));
  }
  paintButtons();
  const some = S.mod !== 'taken' && S.saves.length > 0;
  $('savesBox').hidden = !some;
  if (some) {
    const out = S.people.filter(p => !p.joins && S.saves.some(s => s.party.includes(p.id) || s.gear.includes(p.id)));
    $('savesTitle').textContent = 'Saves with someone from here';
    $('savesText').textContent = S.mod === 'out' ? 'These can crash the game for now. Add this to your game to use them again.'
      : out.length ? `${both(out)} ${out.length > 1 ? 'leave' : 'leaves'} each of these when you load it, change maps and save over it.` : 'These need this app\'s file in the game. Loading one without it can crash it.';
    $('saves').replaceChildren(...S.saves.map(row));
  }
}
async function refresh() { if (busy) return; const j = await call('/api/state'); if (j && JSON.stringify(j) !== JSON.stringify(S)) take(j); }

function renderSettings() {
  $('gamePath').value = S.gamePath ?? ''; $('savesPath').value = S.savesPath ?? '';
  $('gameForm').querySelector('[type=button]').hidden = !S.customGame; $('savesForm').querySelector('[type=button]').hidden = !S.customSaves;
  $('appVersion').textContent = S.appVersion ?? ''; $('file').textContent = S.file ? S.file + (menuWorks() ? `\n${S.gamePath}\\XINPUT1_4.dll` : '') : 'Game not found';
  $('menu').setAttribute('aria-checked', !!S.menu?.on); paintButtons();
  $('menuText').textContent = !S.gamePath ? '' : !S.menu.fits ? 'Not possible with your version of the game. It was made for 1.06.3 and 1.08. Everything else works.'
    : S.menu.taken ? 'Not possible right now: another mod already has a file with the name it needs, XINPUT1_4.dll.'
    : 'Change the party, stats and skills while you play. It needs a second file that runs inside the game. Switch it off if the game or your antivirus has a problem with it.';
}
async function setPath(body) {
  const j = await call('/api/path', body);
  if (j) { take(j); renderSettings(); if ($('settings').open) toast('Folder changed.'); }
}
$('settingsBtn').onclick = () => { renderSettings(); $('settings').showModal(); };
$('menu').onclick = async () => { const on = !S.menu.on; await act('menu', { on }, () => on ? there() ? 'The menu is in your game. Press F1 to open it.' : 'The menu comes along when you add this.' : 'The menu is off.'); renderSettings(); };
$('settingsClose').onclick = () => $('settings').close();
for (const [form, key] of [['gameForm', 'game'], ['savesForm', 'saves'], ['findGame', 'game']]) {
  const f = $(form).matches('form') ? $(form) : $(form).querySelector('form');
  f.onsubmit = e => { e.preventDefault(); setPath({ [key]: f.querySelector('input').value }); };
  const auto = f.querySelector('[type=button]'); if (auto) auto.onclick = () => setPath({ [key]: '' });
}
window.onfocus = refresh;
// Follow the menu in the game while it is open, and notice when the game is closed.
let news;
setInterval(async () => {
  if (busy || document.hidden) return;
  const n = await fetch('/api/news', { headers: { 'X-Token': token } }).then(r => r.ok ? r.json() : news, () => news);
  if (n !== news) { const first = news === undefined; news = n; if (!first) refresh(); }
}, 1500);
new EventSource('/alive?t=' + token);
call('/api/state').then(j => j && take(j));
