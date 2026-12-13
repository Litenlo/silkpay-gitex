import { setupPresentation } from './presentation.js';

const $ = selector => document.querySelector(selector);
const icon = name => `<svg aria-hidden="true"><use href="#${name}"/></svg>`;
const escape = text => String(text).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
const hours = ms => `${Math.floor(ms / 3600000)}h ${String(Math.floor(ms / 60000) % 60).padStart(2, '0')}m`;
const timestamp = ms => new Date(ms).toISOString().slice(5, 16).replace('T', ' ') + ' UTC';
const drawer = $('#drawer');
const panel = $('#panel');
const descriptions = [
  'Mapped customer journeys, pricing rules and acceptance criteria for AED accounts and financing.',
  'Built a shared Pix file with editable screens, imagery, print layouts and right-to-left variations.',
  'Built customer journeys in the browser, including statements, transfers and the final visual redesign.',
  'Worked on the Go APIs, SQLite transactions, French localization and plan comparison.',
  'Checked builds against the acceptance criteria and prepared interactive walkthroughs.',
  'Tested journeys on desktop and mobile, verified the redesign and rehearsed the multilingual release.'
];
const colors = ['#b490ff','#f29fc9','#89bcff','#77d3df','#78d7ae','#e8bd78'];
const gallery = [
  ['Accounts','home','See the available balance, then move money or open a statement. The redesigned home puts common actions next to the current account.','SP-41'],
  ['Transfers · العربية','receipt-ar','The receipt uses right-to-left Arabic text while keeping the AED amount and reference legible.','SP-31'],
  ['Equipment','catalogue','Compare the markup, upfront cost and instalments for the same laptop before saving a plan.','SP-39'],
  ['Agreement · Français','agreement-fr','The agreement records the offer Amina accepted, its fixed total and the payment schedule.','SP-32']
];

$('.hamburger').onclick = () => $('.hamburger').setAttribute('aria-expanded', $('#links').classList.toggle('open'));
$('#links').onclick = () => {
  $('#links').classList.remove('open');
  $('.hamburger').setAttribute('aria-expanded','false');
};
for (const button of document.querySelectorAll('[data-close]')) button.onclick = () => button.closest('dialog').close();
drawer.onclick = event => {
  if (event.target === drawer && !drawer.matches(':hover')) drawer.close();
};

const historyData = await fetch('/report/history.json').then(res => res.json());
const { tickets, agents, elapsedMs, finishedAt, verification } = historyData;
const origin = finishedAt - elapsedMs;
const spans = tickets.flatMap(ticket => ticket.work.map(work => ({...work, ticket}))).sort((a,b) => a.end - b.end);
const statuses = {submitted:'Submitted', released:'Released', rework:'Returned for rework'};
const byRole = id => agents.find(agent => agent.id === id);
const touched = id => tickets.filter(ticket => ticket.work.some(item => item.role === id));
const ticketRow = t => `<button class="ticket-row" data-task="${t.key}"><span class="tag">${t.key}</span>${escape(t.title)}${icon('out')}</button>`;

function showPanel(title, html) {
  $('#panel-title').textContent = title;
  panel.innerHTML = html;
  if (!drawer.open) drawer.showModal();
  else drawer.querySelector('button').focus();
  drawer.scrollTop = 0;
}
function listTasks(role) {
  stop();
  const list = role ? touched(role) : tickets;
  showPanel(role ? byRole(role).title : 'All 41 tasks',
    '<input aria-label="Search tasks" placeholder="Search by number or title…" type="search"><div id="matches"></div>');
  const search = panel.querySelector('input');
  search.oninput = () => {
    const term = search.value.toLowerCase().trim();
    $('#matches').innerHTML = list.filter(t => (t.key+' '+t.title).toLowerCase().includes(term)).map(ticketRow).join('') || '<p>No matching tasks.</p>';
  };
  search.oninput();
  search.focus();
}
function showTask(key) {
  const ticket = tickets.find(t => t.key === key);
  if (!ticket) return;
  stop();
  const screen = gallery.find(t => t[3] === key);
  const links = ticket.dependsOn.map(k => ticketRow(tickets.find(t => t.key === k))).join('');
  showPanel(key + ' · Completed', `<h2>${escape(ticket.title)}</h2><p>${escape(ticket.brief)}</p>
    ${screen ? `<h3>${key === 'SP-41' ? 'Home before the redesign' : 'Final build'}</h3>
      ${key === 'SP-41' ? '<img alt="Previous home layout" src="/report/before-home-1440.png"><h3>After the redesign</h3>' : ''}
      <img alt="${screen[0]}" src="/report/after-${screen[1]}-1440.png">` : ''}
    ${key === 'SP-40' ? `<h3>Tested exhibition build</h3><div class="small">${verification.sha}</div><p>An operator verified the recorded evidence and submitted the final result alongside the agents’ work.</p>` : ''}
    <h3>Assignment history</h3>${ticket.work.map(w => `<div class="record"><b>${byRole(w.role).title}</b>${statuses[w.result]}
      <time>${w.end-w.start<60000 ? '&lt; 1 min' : hours(w.end-w.start)}</time><small>${timestamp(w.start)} → ${timestamp(w.end)}</small>${w.summary ? `<p>${escape(w.summary)}</p>` : ''}</div>`).join('')}
    ${links ? '<h3>Prerequisites</h3>'+links : ''}<button id="back-list" class="inline">← All tasks</button>`);
  $('#back-list').onclick = () => listTasks();
}
document.addEventListener('click', event => {
  const target = event.target.closest('[data-task], [data-agent], [data-source]');
  if (!target) return;
  if (target.dataset.task) showTask(target.dataset.task);
  if (target.dataset.agent) listTasks(target.dataset.agent);
  if (target.hasAttribute('data-source')) showSource();
});
$('#browse').onclick = () => listTasks();
const zipReady = fetch('/health').then(res => res.json()).then(data => data.source).catch(() => false);
async function showSource() {
  const ready = await zipReady;
  showPanel('Source code', `<h2>Run SilkPay locally</h2>
    <p>The Go service, SQLite fixtures, web client, automated tests and narrated presentation run together. The report includes a snapshot of the task history.</p>
    ${ready ? `<a href="/silkpay.zip" download class="btn primary">${icon('down')} Download source ZIP</a>` : '<p class="small">Running from the standalone source tree. No release ZIP is attached.</p>'}
    <h3>With Go 1.27</h3><p>${ready ? 'Unzip the archive and open its silkpay folder.' : 'From the repository root, run the following commands.'}</p>
    <pre>go test ./...\ngo run .</pre><p>Open <code>http://127.0.0.1:8080</code> in a browser. The visitor demo uses fictional money and expires after 30 minutes of inactivity.</p>
    <a class="inline" href="/report/history.json" download>Download the 41 task records ↓</a>`);
}

$('#agents').innerHTML = agents.map((a,i) => `<button class="agent" data-agent="${a.id}">
  <span class="person"><i class="dot"></i>${a.title} ${icon('out')}</span>
  <span class="muted">${descriptions[i]}</span><span class="meta"><span>${touched(a.id).length} tasks</span><span>${hours(a.workedMs)} assigned</span></span></button>`).join('');
$('#checks').innerHTML = verification.checks.map(item => `<div>${icon('check')}${escape(item.check)}</div>`).join('');

const lanes = $('#lanes');
const seek = $('#seek');
const run = $('#run');
const pct = ms => 100 * ms / elapsedMs + '%';
for (const [i,agent] of agents.entries()) {
  const lane = document.createElement('div');
  lane.className = 'lane';
  lane.innerHTML = `<span><i class="dot"></i>${agent.title}</span><div class="track"></div>`;
  lane.style.setProperty('--ink',colors[i]);
  $('.agent[data-agent="'+agent.id+'"]').style.setProperty('--ink',colors[i]);
  for (const w of spans.filter(w => w.role === agent.id)) {
    const bar = document.createElement('button');
    bar.tabIndex = spans.find(item=>item.ticket===w.ticket)===w ? 0 : -1;
    bar.style.left = pct(w.start-origin);
    bar.style.width = pct(w.end-w.start);
    bar.dataset.task = w.ticket.key;
    bar.title = w.ticket.key + ' · ' + w.ticket.title + ' · ' + statuses[w.result];
    bar.setAttribute('aria-label',agent.title+' · '+bar.title);
    if ((w.end-w.start) / elapsedMs > .075) bar.textContent = w.ticket.key;
    lane.lastChild.append(bar);
  }
  lanes.append(lane);
}
const board = $('#board');
const milestones = [...new Set([origin,finishedAt,...tickets.map(t=>t.created),...spans.flatMap(w=>[w.start,w.end])])]
  .filter(ms=>ms>=origin && ms<=finishedAt).sort((a,b)=>a-b);
const compressed = [0];
for (let i=1;i<milestones.length;i++) {
  // Cap the weight of long gaps without changing the displayed timestamps.
  compressed.push(compressed[i-1]+Math.min(180000, milestones[i]-milestones[i-1]));
}
function mapTime(from, to, target) {
  const idx = from.findIndex(value => value>=target);
  if (idx<0) return to.at(-1);
  if (!idx) return to[0];
  const fraction = (target-from[idx-1])/(from[idx]-from[idx-1]);
  return to[idx-1] + fraction*(to[idx]-to[idx-1]);
}
const columns = ['Backlog','Analysis','Pix design','Development','QA','Done'];
const columnColors = ['#888999',colors[0],colors[1],colors[2],colors[5],colors[4]];
let marker = -1;
function renderBoard(now) {
  const current = milestones.findLastIndex(time => time<=now);
  if (current===marker || board.hidden) return;
  marker=current;
  const groups = columns.map(()=>[]);
  for (const t of tickets) {
    if (t.created>now) continue;
    const active = t.work.find(w=>w.start<=now && now<w.end);
    const previous = t.work.findLast(w=>w.end<=now);
    const next = t.work.find(w=>w.start>now);
    const role = active?.role ?? next?.role;
    const stage = t.finished<=now ? 5 : !active && !previous ? 0 :
      role==='analyst'?1:role==='designer'?2:role?.startsWith('developer')?3:4;
    const label = stage===5 ? 'Completed' : active ? byRole(role).title :
      previous?.result==='rework' ? 'Rework' : stage===0 ? 'Backlog' : 'Queued';
    groups[stage].push({t,label,sort:active?Infinity:previous?.end ?? -t.created, active:!!active});
  }
  board.replaceChildren();
  groups.forEach((items,i)=>{
    const lane=document.createElement('div');
    lane.style.setProperty('--ink',columnColors[i]);
    items.sort((a,b)=>b.sort-a.sort);
    lane.innerHTML=`<div><i class="dot"></i>${columns[i]} <span>${items.length}</span></div>`+
      items.slice(0,3).map(({t,label,active})=>`<button class="card ${active?'active':''}" data-task="${t.key}">
      <span>${t.key}</span><b>${escape(t.title)}</b><small>${escape(label)}</small></button>`).join('');
    if (items.length>3) {
      const more = document.createElement('button');
      more.className='more';
      more.textContent='+'+(items.length-3)+' more';
      more.onclick=()=>{stop();showPanel(columns[i]+' · '+hours(now-origin),items.map(({t})=>ticketRow(t)).join(''));};
      lane.append(more);
    }
    board.append(lane);
  });
}
function switchBoard(show) {
  board.hidden=!show;
  lanes.hidden=show;
  $('#board-switch').setAttribute('aria-pressed',show);
  $('#time-switch').setAttribute('aria-pressed',!show);
  paint();
}
$('#board-switch').onclick=()=>switchBoard(true);
$('#time-switch').onclick=()=>switchBoard(false);
let position = Number(seek.value)/10000;
let playing = false, previous = 0, frame;
let initial = true;
function paint() {
  const now = origin + elapsedMs * position;
  renderBoard(now);
  const last = spans.findLast(w => w.end <= now);
  const current = last ?? spans[0];
  const count = tickets.filter(t => t.finished <= now).length;
  $('#completed').textContent = count + ' / 41 complete';
  $('#clock').textContent = hours(elapsedMs*position) + ' / 70h 15m';
  seek.value = Math.round(position*10000);
  seek.setAttribute('aria-valuetext',$('#clock').textContent);
  lanes.style.setProperty('--at',position*100+'%');
  $('#recent').dataset.task = current.ticket.key;
  $('#recent').innerHTML = `<span>${current.ticket.key} · ${byRole(current.role).title}</span>${escape(current.ticket.title)} · ${last ? statuses[last.result] : 'Assigned'} ${icon('out')}`;
}
function stop() {
  playing = false;
  cancelAnimationFrame(frame);
  run.innerHTML = icon('play');
  run.setAttribute('aria-label','Play build replay');
}
function tick(time) {
  const delta = Math.max(0,time-previous)/(1000*Number($('#duration').value));
  if ($('#compress').checked) {
    const next = mapTime(milestones, compressed, origin+position*elapsedMs)+delta*compressed.at(-1);
    position = (mapTime(compressed,milestones,next)-origin)/elapsedMs;
  } else position = Math.min(1,position+delta);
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
  run.setAttribute('aria-label','Pause build replay');
  run.innerHTML = icon('pause');
  previous = performance.now();
  frame = requestAnimationFrame(tick);
};
$('#rewind').onclick = () => {stop(); position=0; paint();};
seek.oninput = () => {initial=false; position=Number(seek.value)/10000; paint();};
paint();

function selectScreen(index) {
  const [name,file,description,key] = gallery[index];
  $('.screen source').srcset = '/report/after-'+file+'-390.png';
  $('.screen img').src = '/report/after-'+file+'-1440.png';
  $('.screen img').alt = 'SilkPay · '+name;
  $('.screen').scrollTop = 0;
  $('#description').textContent = description;
  $('#inspect').textContent = 'View task '+key+' ↗';
  $('#inspect').dataset.task = key;
  Array.from($('.tabs').children).forEach((el,i) => el.setAttribute('aria-pressed',i===index));
}
gallery.forEach(([label],i) => {
  const button = document.createElement('button');
  button.textContent = label;
  button.onclick = () => selectScreen(i);
  $('.tabs').append(button);
});
selectScreen(0);
setupPresentation(stop);

function openLinkedTask() {
  const task = /^#(SP-\d{2})$/.exec(location.hash);
  if (task) showTask(task[1]);
}
window.addEventListener('hashchange',openLinkedTask);
openLinkedTask();
