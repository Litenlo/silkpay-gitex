import { base, lang, number, t } from './locale.js';

export function node(tag, text, cls) {
  const element = document.createElement(tag);
  if (text !== undefined && text !== null) element.textContent = text;
  if (cls) element.className = cls;
  return element;
}

export const reportDate = (ms) =>
  new Intl.DateTimeFormat(lang === 'en' ? 'en-GB' : lang, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    timeZone: 'Asia/Dubai',
  }).format(ms);

export const reportLabel = (run) => t(run.result === 'submitted' ? 'Final report' : 'Returned for rework');

// Center's outcomes identify actual reviews. A handoff can have several copies
// of the same report. Only the numbered rework bundles and each reviewer's
// submitted report count towards the archive.
export function collectReports(tickets, byID, agents) {
  const rows = [];
  for (const ticket of tickets) {
    const history = ticket.work.filter(
      (w) => w.role.startsWith('qa') && ['submitted', 'rework'].includes(w.result)
    );
    const runs = history.map((event, index) => {
      const prefix =
        event.result === 'rework' ? 'rework-' + (index + 1) + '-' : event.role === 'qa-b' ? 'qa-b/' : '';
      const stem = ticket.key + '/' + prefix + 'qa-report.';
      const file = byID.get(stem + 'json') || byID.get(stem + 'md');
      const reviewer =
        ticket.key === 'SP-40'
          ? t('QA and exhibition operator')
          : agents.find((a) => a.id === event.role).title;
      return { ...event, file, reviewer, title: ticket.title, key: ticket.key, index };
    });
    runs.forEach((run) => {
      run.file.review = run;
      run.related = runs.filter((r) => r !== run);
      rows.push(run);
    });
    // The local reviewer folder can still contain the last returned attempt
    // when another reviewer completed the retest. These copies are byte-checked
    // against their numbered bundle by the archive test.
    for (const alias of ['qa-report.json', 'qa-retest/qa-report.json']) {
      const copy = byID.get(ticket.key + '/' + alias);
      if (copy && !copy.review) copy.review = runs.findLast((run) => run.result === 'rework');
    }
  }
  return rows.sort((a, b) => b.end - a.end);
}

export function setupReports(runs, byID) {
  const $ = (selector) => document.querySelector(selector);
  const perPage = 6;
  const tabs = $('#review-filter'),
    list = $('#report-list'),
    search = $('#report-search');
  const prev = $('#older-back'),
    next = $('#older-next');
  const groups = [
    ['submitted', 'Final reports'],
    ['rework', 'Sent back'],
    ['all', 'All runs'],
  ];
  let group = 'submitted',
    page = 0;
  for (const path of ['after-home-1440.png', 'after-receipt-ar-390.png']) {
    const img = node('img');
    img.loading = 'lazy';
    img.alt = '';
    img.src = base + '/report/library/' + byID.get('SP-40/qa-b/' + path).file;
    $('#release-shots').append(img);
  }
  const select = (key) => runs.filter((run) => key === 'all' || run.result === key);
  for (const [key, label] of groups) {
    const button = node('button', t(label));
    button.dataset.outcome = key;
    button.append(node('span', number(select(key).length)));
    button.onclick = () => {
      group = key;
      page = 0;
      render();
    };
    tabs.append(button);
  }
  function reportRow(run) {
    const link = node('a', null, 'review-row');
    link.href = '#file/' + run.file.id;
    const task = node('div');
    task.append(node('strong', run.title), node('small', run.reviewer));
    const stamp = node('time', reportDate(run.end));
    stamp.dateTime = new Date(run.end).toISOString();
    const status = node('span', reportLabel(run), 'outcome ' + run.result);
    const arrow = node('span', '↗', 'review-arrow');
    arrow.setAttribute('aria-hidden', 'true');
    link.append(node('bdi', run.key, 'review-key'), task, status, stamp, arrow);
    return link;
  }
  function render() {
    const term = search.value.trim().toLowerCase();
    const matches = select(group).filter((run) =>
      [run.key, run.title, run.reviewer, run.summary].join(' ').toLowerCase().includes(term)
    );
    const offset = page * perPage;
    for (const button of tabs.children) button.setAttribute('aria-pressed', button.dataset.outcome === group);
    list.replaceChildren(...matches.slice(offset, offset + perPage).map(reportRow));
    if (!matches.length) list.append(node('p', t('No matching reports.'), 'empty'));
    $('#report-count').textContent =
      (matches.length
        ? number(offset + 1) + '–' + number(Math.min(offset + perPage, matches.length)) + ' / '
        : '') +
      number(matches.length) +
      ' ' +
      t('reports');
    prev.disabled = !page;
    next.disabled = offset + perPage >= matches.length;
  }
  function move(delta) {
    page += delta;
    render();
    $('#reviews').scrollIntoView({ block: 'start' });
  }
  prev.onclick = () => move(-1);
  next.onclick = () => move(1);
  search.oninput = () => {
    page = 0;
    render();
  };
  render();
}
