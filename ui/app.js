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
const there = () => S.mod === 'in', joining = () => S.people.filter(p => p.joins);
const both = list => list.map(p => p.name).join(', ').replace(/, ([^,]*)$/, ' and $1'), nameOf = id => S.people.find(p => p.id === id).name;
const ACTIONS = {
  add: ['Add to game', () => act('add', {}, () => `${both(joining())} ${joining().length > 1 ? 'are' : 'is'} in your game. Start it and load a save.`)],
  update: ['Update', () => act('add', {}, () => 'Up to date. Start the game, load a save and change maps.')],
  remove: ['Remove from game', remove],
};
async function act(what, body, done) {
  if (busy) return;
  busy = true; paintButtons();
  const j = await call('/api/' + what, body); busy = false;
  if (j) { take(j); toast(done()); } else refresh();
}
// Turning someone off or on. In the game, that takes effect the next time the player changes maps.
function choose(id, joins) {
  const who = S.people.filter(p => p.id === id ? joins : p.joins).map(p => p.id);
  act('who', { who }, () => !there() ? `${nameOf(id)} ${joins ? 'will join' : 'stays out'}.` : joins ? `${nameOf(id)} joins the next time you change maps.` : `${nameOf(id)} leaves the next time you change maps.`);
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
    const a = await ask(`${them} ${them.includes(' and ') ? 'are' : 'is'} still in ${saves(S.saves.length)}`, leaving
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
  // What needs the 2nd Chapter, and how to do without it.
  const guests = joining().filter(p => p.guest), from2nd = guests.length || S.sequel.on;
  const without = guests.length ? `switch ${both(guests)} off${S.sequel.on ? ', and Loewe goes back to his 1st Chapter version too' : ''}` : "switch Loewe's 2nd Chapter version off below";
  if (from2nd && !S.sequel.found) return ['The 2nd Chapter is missing', `${[guests.length && both(guests), S.sequel.on && "Loewe's coat and new crafts"].filter(Boolean).join(' and ')} ${guests.length > 1 || S.sequel.on ? 'come' : 'comes'} from your copy of Trails in the Sky 2nd Chapter. ${there() ? "What is in your game keeps working, but the app can't update it. " : ''}Install the 2nd Chapter again, or ${without}.`, there() ? ['remove'] : []];
  const drop = [guests.length && `switch ${both(guests)} off`, S.sequel.on && "switch Loewe's 2nd Chapter version off below"].filter(Boolean).join(' and ');
  if (problem) return ["This doesn't fit your version of the game", `${problem} Nothing was changed. Look for a newer version of this app${drop && `, or ${drop}`}.`, there() ? ['remove'] : []];
  if (stale) return ['Your game needs an update', 'Your game files or this app changed since you added this. Update it before you play on, so the game uses the newest files.', ['update', 'remove']];
  if (mod === 'out') return ['Choose who comes along', "They join Estelle's party at her level the first time you change maps. When the party is full, or a story scene needs it to itself, they step out and come back later.", ['add']];
  if (who) return [`${who} ${many ? 'are' : 'is'} in your game`, `${many ? 'They join' : 'He joins'} the next time you change maps, at the level Estelle has then. Save in a new slot, so you always have one without ${many ? "them. If there isn't room for everyone, they come in this order" : 'him'}.`, ['remove']];
  return S.saves.length
    ? ['Everyone is leaving', 'Load each save below, change maps and save over it. Then come back here.', ['remove']]
    : ['Everyone has left your saves', 'None of your saves need this anymore.', ['remove']];
}
let shown = '';
function paintButtons() {
  for (const b of $('actions').children) b.disabled = busy || S.running || b.dataset.what === 'add' && !joining().length;
  const needs2nd = b => b.id === 'version' ? !S.sequel.on : S.people.some(p => p.id === b.dataset.who && p.guest && !p.joins);
  for (const b of document.querySelectorAll('.switch')) b.disabled = busy || there() && S.running || S.mod === 'taken' || !S.sequel.found && needs2nd(b);
}

const inSave = s => [s.party.length && `${both(S.people.filter(p => s.party.includes(p.id)))} in the party.`, s.gear.length && `${both(S.people.filter(p => s.gear.includes(p.id)))} ${s.gear.length > 1 ? 'have' : 'has'} your gear or quartz.`].filter(Boolean).join(' ');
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
  10804: ['Afterglow Smasher', 'One enormous blow against one enemy. It never misses. Works as an S-Break too.'],
};
const ABOUT = {
  loewe: "Only he can use his sword, Kernviter, which has the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
  walter: "He is only in the 2nd Chapter, so the app makes him from your copy of it. Only he can use his gloves, the Hungry Wolf, which have the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
  richard: "Only he can use his sword, the Luminous Blade, which has the stats of Joshua's best weapon. His orbment is one line, and every slot takes any quartz.",
};
const S_CRAFTS = ['11705', '11707', '10804', '12005'], LETTERS = { D: 100, C: 150, B: 200, A: 250, S: 300, SS: 350 }, TIERS = ['', '15%', '30%', '45%'];
let vals = {}, opened = null;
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
    const parts = [note?.(v), changed && !plain && `Original: ${show ? show(f.orig) : f.orig + unit}`].filter(Boolean);
    text.textContent = parts.join('. '); text.hidden = !parts.length; box.classList.toggle('changed', changed);
  };
  const apply = (n, skip) => { set(n); paint(skip); paintChanges(); };
  range.oninput = () => apply(+range.value, range);
  if (!show) { num.oninput = () => { if (num.validity.valid) apply(+num.value, num); }; num.onblur = () => paint(); }
  paint();
  return box;
}
// The highest number each kind takes. The app checks the same limits.
const LIMITS = { power: 99999, cost: 200, recovery: 9999, stun: 99999, chance: 100, turns: 99, delay: 999, hp: 99999, stat: 9999, speed: 999, acc: 999, crt: 999, eva: 999, aev: 999 };
const isStats = c => c.id.endsWith('.stats');
function numbers(c) {
  const v = vals[c.id], basic = el('div'), groups = el('div', { className: 'groups' }), S_ = S_CRAFTS.includes(c.id);
  const kinds = {
    power: { label: 'Power', max: 500, step: 5, marks: LETTERS, note: () => c.id === '11706' ? 'For each of the two hits' : '' },
    cost: { label: S_ ? 'CP needed' : 'CP cost', max: 200, step: 5, note: () => S_ ? 'Always uses up all his CP' : '' },
    recovery: { label: 'Recovery time', max: 200, step: 5, note: () => c.id === '11704' ? "The double's own attacks stay as they are" : '' },
    stun: { label: 'Stun', max: 500, step: 10 },
    chance: { label: 'Chance', max: 100, step: 5, unit: '%' },
    turns: { label: 'Turns', max: 10, note: n => n ? '' : "Uses the game's default" },
    delay: { label: 'Amount', max: 150, step: 5 },
    hp: { max: 10000, step: 100 }, stat: { max: 3000, step: 10 }, speed: { max: 300, step: 5, note: n => n ? 'Twice the SPD is half the wait' : '' }, acc: { max: 200, step: 5 },
    crt: { max: 100, step: 5, unit: '%', note: n => n ? 'His chance of critical hits' : '' }, eva: { max: 200, step: 5 }, aev: { max: 100, step: 5, unit: '%', note: n => n ? 'His chance to dodge arts' : '' },
    tier: { label: 'Strength', max: 3, show: n => `${'↓'.repeat(n)} ${TIERS[n]}` },
  };
  if (isStats(c)) for (const part of [c.fields.slice(0, 5), c.fields.slice(5)])
    groups.append(el('section', {}, ...part.map(f => slider({ ...kinds[f.kind], f, plain: true, label: f.key, get: () => v[f.key], set: n => v[f.key] = n }))));
  else for (const f of c.fields) {
    const alone = c.fields.filter(x => f.name && x.name === f.name).length === 1, k = kinds[f.kind];
    let box = basic;
    if (f.name && !alone) {
      box = [...groups.children].find(g => g.dataset.name === f.name);
      if (!box) { box = el('section', {}, el('h4', { textContent: f.name })); box.dataset.name = f.name; groups.append(box); }
    }
    box.append(slider({ ...k, f, label: alone ? `${f.name} chance` : k.label, get: () => v[f.key], set: n => v[f.key] = n }));
  }
  const reset = el('button', { textContent: isStats(c) ? 'Remove bonuses' : 'Back to original', className: 'reset', onclick: () => { for (const f of c.fields) v[f.key] = f.orig; renderPeople(); $('people').querySelector('[aria-expanded=true]').focus(); } });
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
function renderPeople() {
  $('people').replaceChildren(...S.people.map(p => el('section', { className: 'person' }, el('h3', { textContent: p.name }), el('p', { textContent: ABOUT[p.id] }), ...(p.id === 'loewe' ? [versionBox()] : []), el('div', { className: 'crafts' }, craftBox(p.stats), ...p.crafts.filter(c => all().includes(c)).map(craftBox)))));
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
  $('needs').hidden = S.sequel.found || !S.people.some(p => p.guest && !p.joins);
  paintButtons();
}
// What changes while a slider moves: the line under each name, and the bar at the bottom.
function paintChanges() {
  for (const c of all()) {
    const box = $('people').querySelector(`[data-id="${c.id}"]`);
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
  const keep = pending(every()).length > 0, before = JSON.stringify([all(), S.sequel]);
  S = state;
  for (const c of every()) if (!keep || !vals[c.id]) vals[c.id] = inGame(c);
  const now = JSON.stringify([all(), S.sequel]);
  if (now !== before && (!keep || JSON.stringify(S.sequel) !== JSON.stringify(JSON.parse(before)[1]))) renderPeople(); else { paintPeople(); paintChanges(); }
  $('findGame').hidden = !!S.gamePath; $('main').hidden = !S.gamePath;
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
  $('appVersion').textContent = S.appVersion ?? ''; $('file').textContent = S.file || 'Game not found';
}
async function setPath(body) {
  const j = await call('/api/path', body);
  if (j) { take(j); renderSettings(); if ($('settings').open) toast('Folder changed.'); }
}
$('settingsBtn').onclick = () => { renderSettings(); $('settings').showModal(); };
$('settingsClose').onclick = () => $('settings').close();
for (const [form, key] of [['gameForm', 'game'], ['savesForm', 'saves'], ['findGame', 'game']]) {
  const f = $(form).matches('form') ? $(form) : $(form).querySelector('form');
  f.onsubmit = e => { e.preventDefault(); setPath({ [key]: f.querySelector('input').value }); };
  const auto = f.querySelector('[type=button]'); if (auto) auto.onclick = () => setPath({ [key]: '' });
}
window.onfocus = refresh;
new EventSource('/alive?t=' + token);
call('/api/state').then(j => j && take(j));
