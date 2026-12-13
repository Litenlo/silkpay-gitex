import {
  base,
  taskURL,
  lang,
  setupLocale,
  t,
  translatedTitle,
  localize,
  timeLabel as hours,
} from './locale.js';
import { setupLibrary } from './library.js';
import { buildClock, recorded } from './timing.js';
import { setupPresentation } from './presentation.js';

const $ = (selector) => document.querySelector(selector);
const icon = (name) => `<svg aria-hidden="true"><use href="#${name}"/></svg>`;
const escape = (text) =>
  String(text).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
setupLocale();
const page = document.documentElement.dataset.page;
const browserEdition = document.documentElement.dataset.runtime === 'browser';

// Existing public links used fragments. The original anchor is kept for the
// reader, including nested review, file and category links.
function followOldLinks() {
  const hash = location.hash;
  const oldLang = new URLSearchParams(location.search).get('lang');
  const language = ['ar', 'fr', 'en'].includes(oldLang) ? oldLang : lang;
  const root = base + '/' + language + '/';
  if (/^#SP-\d{2}$/.test(hash)) {
    location.replace(root + 'artifacts/' + hash.slice(1).toLowerCase() + '/');
  } else if (
    page !== 'artifacts' &&
    /^#(file\/|(?:library|testing-files|testing|artifacts|requirements|design|development)$)/.test(hash)
  ) {
    location.replace(root + 'artifacts/' + hash);
  } else if (page === 'home' && ['#build', '#product'].includes(hash)) {
    location.replace(root + (hash === '#build' ? 'build/' : 'demo/'));
  } else if (location.pathname === base + '/' || lang !== language) {
    location.replace(root + hash);
  }
}
followOldLinks();
window.addEventListener('hashchange', followOldLinks);
const timestamp = (ms) => new Date(ms).toISOString().slice(5, 16).replace('T', ' ') + ' UTC';
const drawer = $('#drawer');
const panel = $('#panel');
const descriptions = [
  'Mapped customer journeys, pricing rules and acceptance criteria for AED accounts and financing.',
  'Built a shared Pix file with editable screens, imagery, print layouts and right-to-left variations.',
  'Built customer journeys in the browser, including statements, transfers and the final visual redesign.',
  'Worked on the Go APIs, SQLite transactions, French localization and plan comparison.',
  'Checked builds against the acceptance criteria and prepared interactive walkthroughs.',
  'Tested journeys on desktop and mobile, verified the redesign and rehearsed the multilingual release.',
];
const colors = ['#b490ff', '#f29fc9', '#89bcff', '#77d3df', '#78d7ae', '#e8bd78'];
const gallery = [
  [
    'Accounts',
    'home',
    'See the available balance, then move money or open a statement. The redesigned home puts common actions next to the current account.',
    'SP-41',
  ],
  [
    'Transfers · العربية',
    'receipt-ar',
    'The receipt uses right-to-left Arabic text while keeping the AED amount and reference legible.',
    'SP-31',
  ],
  [
    'Equipment',
    'catalogue',
    'Compare the markup, upfront cost and instalments for the same laptop before saving a plan.',
    'SP-39',
  ],
  [
    'Agreement · Français',
    'agreement-fr',
    'The agreement records the offer Amina accepted, its fixed total and the payment schedule.',
    'SP-32',
  ],
];

$('.hamburger').onclick = () =>
  $('.hamburger').setAttribute('aria-expanded', $('#links').classList.toggle('open'));
$('#links').onclick = () => {
  $('#links').classList.remove('open');
  $('.hamburger').setAttribute('aria-expanded', 'false');
};
for (const button of document.querySelectorAll('[data-close]'))
  button.onclick = () => button.closest('dialog').close();
drawer.onclick = (event) => {
  if (event.target === drawer && !drawer.matches(':hover')) drawer.close();
};

const historyData = await fetch(base + '/report/history.json').then((res) => res.json());
const { verification } = historyData;
const tickets = historyData.tickets.map((ticket) => ({ ...ticket, title: translatedTitle(ticket) }));
const {
  tickets: replay,
  agents,
  stageMs,
  agentMs,
} = buildClock({
  ...historyData,
  tickets,
  agents: historyData.agents.map((a) => ({ ...a, title: t(a.title) })),
});
for (const el of document.querySelectorAll('[data-total]')) el.textContent = hours(stageMs);
if ($('[data-agents-total]')) $('[data-agents-total]').textContent = hours(agentMs);
const spans = replay
  .flatMap((ticket) => ticket.work.map((work) => ({ ...work, ticket })))
  .sort((a, b) => a.end - b.end);
const statuses = { submitted: t('Submitted'), released: t('Released'), rework: t('Returned for rework') };
const byRole = (id) => agents.find((agent) => agent.id === id);
const touched = (id) => tickets.filter((ticket) => ticket.work.some((item) => item.role === id));
const ticketRow = (t) =>
  `<button class="ticket-row" data-task="${t.key}"><span class="tag">${t.key}</span>${escape(t.title)}${icon('out')}</button>`;

function showPanel(title, html) {
  $('#panel-title').textContent = t(title);
  panel.innerHTML = html;
  localize(panel);
  if (!drawer.open) drawer.showModal();
  else drawer.querySelector('button').focus();
  drawer.scrollTop = 0;
}
function listTasks(role) {
  stop();
  const list = role ? touched(role) : tickets;
  showPanel(
    role ? byRole(role).title : 'All 41 tasks',
    '<input aria-label="Search tasks" placeholder="Search by number or title…" type="search"><div id="matches"></div>'
  );
  const search = panel.querySelector('input');
  search.oninput = () => {
    const term = search.value.toLowerCase().trim();
    $('#matches').innerHTML =
      list
        .filter((t) => (t.key + ' ' + t.title).toLowerCase().includes(term))
        .map(ticketRow)
        .join('') || '<p>' + t('No matching tasks.') + '</p>';
  };
  search.oninput();
  search.focus();
}
function showTask(key) {
  const ticket = tickets.find((t) => t.key === key);
  if (!ticket) return;
  stop();
  const screen = gallery.find((t) => t[3] === key);
  const links = ticket.dependsOn.map((k) => ticketRow(tickets.find((t) => t.key === k))).join('');
  showPanel(
    key + ' · ' + t('Completed'),
    `<h2>${escape(ticket.title)}</h2><a class="inline" href="${taskURL(key)}">${t('Open task page')} ↗</a><div id="attachments"></div>
    <h3>Original brief</h3><p data-original dir="ltr" lang="en">${escape(ticket.brief)}</p>
    ${
      screen
        ? `<h3>${key === 'SP-41' ? 'Home before the redesign' : 'Final build'}</h3>
      ${key === 'SP-41' ? `<img alt="Previous home layout" src="${base}/report/before-home-1440.png"><h3>After the redesign</h3>` : ''}
      <img alt="${screen[0]}" src="${base}/report/after-${screen[1]}-1440.png">`
        : ''
    }
    ${key === 'SP-40' ? `<h3>Tested exhibition build</h3><div class="small">${verification.sha}</div><p>An operator verified the recorded evidence and submitted the final result alongside the agents’ work.</p>` : ''}
    <h3>Assignment history</h3>${ticket.work
      .map(
        (w) => `<div class="record"><b>${byRole(w.role).title}</b>${statuses[w.result]}
      <time>${!recorded(w) ? 'Excluded' : w.end - w.start < 60000 ? '&lt; 1 min' : hours(w.end - w.start)}</time><small dir="ltr">${timestamp(w.start)} → ${timestamp(w.end)}</small>${w.summary ? `<p lang="en" data-original dir="ltr">${escape(w.summary)}</p>` : ''}</div>`
      )
      .join('')}
    ${links ? '<h3>Prerequisites</h3>' + links : ''}<button id="back-list" class="inline">← All tasks</button>`
  );
  library?.attach($('#attachments'), key);
  $('#back-list').onclick = () => listTasks();
}
document.addEventListener('click', (event) => {
  const target = event.target.closest('[data-task], [data-agent], [data-source]');
  if (!target) return;
  if (target.dataset.task) showTask(target.dataset.task);
  if (target.dataset.agent) listTasks(target.dataset.agent);
  if (target.hasAttribute('data-source')) showSource();
});
if ($('#browse')) $('#browse').onclick = () => listTasks();
const zipReady = browserEdition
  ? Promise.resolve(true)
  : fetch('/health')
      .then((res) => res.json())
      .then((data) => data.source)
      .catch(() => false);
async function showSource() {
  const ready = await zipReady;
  showPanel(
    'Source code',
    `<h2>Run SilkPay locally</h2><a class="inline" href="https://github.com/Litenlo/silkpay-gitex" target="_blank" rel="noopener">GitHub ↗</a>
    <p>The Go service, SQLite fixtures, web client, automated tests and narrated presentation run together. The report includes a snapshot of the task history.</p>
    ${ready ? `<a href="${base}/silkpay.zip" download class="btn primary">${icon('down')} Download source ZIP</a>` : '<p class="small">Running from the standalone source tree. No release ZIP is attached.</p>'}
    <h3>With Go 1.27</h3><p>${ready ? 'Unzip the archive and open its silkpay folder.' : 'From the repository root, run the following commands.'}</p>
    <pre dir="ltr">go test ./...\ngo run .</pre><p>Open <code dir="ltr">http://127.0.0.1:8080</code> in a browser. The visitor demo uses fictional money and expires after 30 minutes of inactivity.</p>
    <a class="inline" href="${base}/report/history.json" download>Download the 41 task records ↓</a>`
  );
}

if ($('#agents')) {
  $('#agents').innerHTML = agents
    .map(
      (a, i) => `<button class="agent" data-agent="${a.id}">
  <span class="person"><i class="dot"></i>${a.title} ${icon('out')}</span>
  <span class="muted">${t(descriptions[i])}</span><span class="meta"><span>${touched(a.id).length} ${t('tasks')}</span><span>${hours(a.stageMs)} ${t('stage time')}</span></span></button>`
    )
    .join('');
  document
    .querySelectorAll('.agent[data-agent]')
    .forEach((el, i) => el.style.setProperty('--ink', colors[i]));
}
const stop = $('#build') ? setupReplay() : () => {};
function setupReplay() {
  const lanes = $('#lanes');
  const seek = $('#seek');
  const run = $('#run');
  const pct = (ms) => (100 * ms) / stageMs + '%';
  for (const [i, agent] of agents.entries()) {
    const lane = document.createElement('div');
    lane.className = 'lane';
    lane.innerHTML = `<span><i class="dot"></i>${agent.title}</span><div class="track"></div>`;
    lane.style.setProperty('--ink', colors[i]);
    for (const w of spans.filter((w) => w.role === agent.id)) {
      const bar = document.createElement('button');
      bar.tabIndex = spans.find((item) => item.ticket === w.ticket) === w ? 0 : -1;
      bar.style.left = pct(w.start);
      bar.style.width = pct(w.end - w.start);
      bar.dataset.task = w.ticket.key;
      bar.title =
        w.ticket.key +
        ' · ' +
        w.ticket.title +
        ' · ' +
        statuses[w.result] +
        ' · ' +
        (w.end - w.start < 60000 ? t('< 1 min') : hours(w.end - w.start));
      bar.setAttribute('aria-label', agent.title + ' · ' + bar.title);
      if ((w.end - w.start) / stageMs > 0.05) bar.textContent = w.ticket.key;
      lane.lastChild.append(bar);
    }
    lanes.append(lane);
  }
  const board = $('#board');
  const milestones = [
    ...new Set([0, stageMs, ...replay.map((t) => t.created), ...spans.flatMap((w) => [w.start, w.end])]),
  ]
    .filter((ms) => ms >= 0 && ms <= stageMs)
    .sort((a, b) => a - b);
  // Even pacing gives each transition a beat, including instant resubmissions.
  const beats = milestones.map((_, i) => i);
  function mapTime(from, to, target) {
    const idx = from.findIndex((value) => value >= target);
    if (idx < 0) return to.at(-1);
    if (!idx) return to[0];
    const fraction = (target - from[idx - 1]) / (from[idx] - from[idx - 1]);
    return to[idx - 1] + fraction * (to[idx] - to[idx - 1]);
  }
  const columns = ['Backlog', 'Analysis', 'Pix design', 'Development', 'QA', 'Done'].map(t);
  const columnColors = ['#888999', colors[0], colors[1], colors[2], colors[5], colors[4]];
  let marker = -1;
  function renderBoard(now) {
    const current = milestones.findLastIndex((time) => time <= now);
    if (current === marker || board.hidden) return;
    marker = current;
    const groups = columns.map(() => []);
    for (const ticket of replay) {
      if (ticket.created > now) continue;
      const active = ticket.work.find((w) => w.start <= now && now < w.end);
      const previous = ticket.work.findLast((w) => w.end <= now);
      const next = ticket.work.find((w) => w.start > now);
      const role = active?.role ?? next?.role;
      const stage =
        ticket.finished <= now
          ? 5
          : !active && !previous
            ? 0
            : role === 'analyst'
              ? 1
              : role === 'designer'
                ? 2
                : role?.startsWith('developer')
                  ? 3
                  : 4;
      const label =
        stage === 5
          ? 'Completed'
          : active
            ? byRole(role).title
            : previous?.result === 'rework'
              ? 'Rework'
              : stage === 0
                ? 'Backlog'
                : 'Queued';
      groups[stage].push({
        t: ticket,
        label: t(label),
        sort: active ? Infinity : (previous?.end ?? -ticket.created),
        active: !!active,
      });
    }
    board.replaceChildren();
    groups.forEach((items, i) => {
      const lane = document.createElement('div');
      lane.style.setProperty('--ink', columnColors[i]);
      items.sort((a, b) => b.sort - a.sort);
      lane.innerHTML =
        `<div><i class="dot"></i>${columns[i]} <span>${items.length}</span></div>` +
        items
          .slice(0, 3)
          .map(
            ({ t, label, active }) => `<button class="card ${active ? 'active' : ''}" data-task="${t.key}">
      <span>${t.key}</span><b>${escape(t.title)}</b><small>${escape(label)}</small></button>`
          )
          .join('');
      if (items.length > 3) {
        const more = document.createElement('button');
        more.className = 'more';
        more.textContent = '+' + (items.length - 3) + ' ' + t('more');
        more.onclick = () => {
          stop();
          showPanel(columns[i] + ' · ' + hours(now), items.map(({ t }) => ticketRow(t)).join(''));
        };
        lane.append(more);
      }
      board.append(lane);
    });
  }
  function switchBoard(show) {
    board.hidden = !show;
    lanes.hidden = show;
    $('#board-switch').setAttribute('aria-pressed', show);
    $('#time-switch').setAttribute('aria-pressed', !show);
    paint();
  }
  $('#board-switch').onclick = () => switchBoard(true);
  $('#time-switch').onclick = () => switchBoard(false);
  let position = Number(seek.value) / 10000;
  let playing = false,
    previous = 0,
    frame;
  let initial = true;
  function paint() {
    const now = stageMs * position;
    renderBoard(now);
    const last = spans.findLast((w) => w.end <= now);
    const current = last ?? spans[0];
    const count = replay.filter((t) => t.finished <= now).length;
    $('#completed').textContent = count + ' / 41 ' + t('complete');
    $('#clock').textContent = hours(stageMs * position) + ' / ' + hours(stageMs);
    seek.value = Math.round(position * 10000);
    seek.setAttribute('aria-valuetext', $('#clock').textContent);
    lanes.style.setProperty('--at', position * 100 + '%');
    $('#recent').dataset.task = current.ticket.key;
    $('#recent').innerHTML =
      `<span>${current.ticket.key} · ${byRole(current.role).title}</span>${escape(current.ticket.title)} · ${last ? statuses[last.result] : t('Assigned')} ${icon('out')}`;
  }
  function stop() {
    playing = false;
    cancelAnimationFrame(frame);
    run.innerHTML = icon('play');
    run.setAttribute('aria-label', t('Play build replay'));
  }
  function tick(time) {
    const delta = Math.max(0, time - previous) / (1000 * Number($('#duration').value));
    if ($('#compress').checked) {
      const next = mapTime(milestones, beats, position * stageMs) + delta * beats.at(-1);
      position = mapTime(beats, milestones, next) / stageMs;
    } else position = Math.min(1, position + delta);
    previous = time;
    paint();
    if (position === 1) stop();
    else frame = requestAnimationFrame(tick);
  }
  run.onclick = () => {
    if (playing) return stop();
    if (initial || position === 1) position = 0;
    initial = false;
    playing = true;
    run.setAttribute('aria-label', t('Pause build replay'));
    run.innerHTML = icon('pause');
    previous = performance.now();
    frame = requestAnimationFrame(tick);
  };
  $('#rewind').onclick = () => {
    stop();
    position = 0;
    paint();
  };
  seek.oninput = () => {
    initial = false;
    position = Number(seek.value) / 10000;
    paint();
  };
  paint();
  return stop;
}

function selectScreen(index) {
  const [name, file, description, key] = gallery[index];
  $('.screen source').srcset = base + '/report/after-' + file + '-390.png';
  $('.screen img').src = base + '/report/after-' + file + '-1440.png';
  $('.screen img').alt = 'SilkPay · ' + t(name);
  $('.screen').scrollTop = 0;
  $('#description').textContent = t(description);
  $('#inspect').textContent = t('View task') + ' ' + key + ' ↗';
  $('#inspect').dataset.task = key;
  Array.from($('.tabs').children).forEach((el, i) => el.setAttribute('aria-pressed', i === index));
}
if ($('#product')) {
  gallery.forEach(([label], i) => {
    const button = document.createElement('button');
    button.textContent = t(label);
    button.onclick = () => selectScreen(i);
    $('.tabs').append(button);
  });
  selectScreen(0);
}
if ($('#theatre')) setupPresentation(stop, listTasks);
const library = $('#artifacts') ? setupLibrary(tickets, stop, showTask, agents) : null;
