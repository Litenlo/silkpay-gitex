import { t, number } from './locale.js';
import { collectReports, setupReports, node as create } from './reviews.js';
import { renderRecord } from './records.js';

const $ = (selector) => document.querySelector(selector);
const root = '/report/library/';
const groups = {
  all: 'All files',
  requirements: 'Requirements',
  pix: 'Pix designs',
  development: 'Development',
  qa: 'Testing',
};
const sections = {
  all: '#artifacts',
  requirements: '#requirements',
  pix: '#design',
  development: '#development',
  qa: '#testing',
};
const sectionGroups = new Map(Object.entries(sections).map(([id, hash]) => [hash, id]));
sectionGroups.set('#library', 'all'); // Existing links to the old file index.
sectionGroups.set('#testing-files', 'qa');
const featured = [
  'SP-01/requirements.md',
  'SP-41/home-1440.png',
  'SP-40/qa-b/qa-report.json',
  'SP-31/pix-proof-2bf13e12.html',
  'SP-41/design-handoff.md',
  'SP-28/icon-library.png',
];
const size = 6;
const linkFor = (item) => '#file/' + item.id;
const extOf = (item) => item.id.split('.').pop().replace(/^mjs$/, 'js');
const fileName = (item) => item.id.split('/').pop();
const typeOf = (item) =>
  item.review ? t('Test report') : extOf(item) === 'html' ? t('Pix export') : extOf(item).toUpperCase();
const byFeature = (item) => {
  const n = featured.indexOf(item.id);
  if (n >= 0) return n;
  return featured.length + ['md', 'html', 'png', 'json', 'csv', 'js'].indexOf(extOf(item));
};
const searchKey = (text) => text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '');
const fetchFile = async (path) => {
  const res = await fetch(root + path);
  if (!res.ok) throw Error(path);
  return res;
};

export function setupLibrary(tickets, stop, showTask, agents) {
  const tasks = new Map(tickets.map((ticket) => [ticket.key, ticket]));
  const reader = $('#reader'),
    preview = $('#preview'),
    search = $('#file-search'),
    format = $('#format');
  const list = $('#files'),
    filters = $('#categories');
  const byID = new Map();
  $('#print-file').onclick = () => window.print();
  let group = 'all',
    page = 0,
    items = [],
    current,
    origin = '#artifacts';
  let directFile = false;
  const trail = [];
  const back = $('#reader-back');
  // Print all nested observations, including details closed on screen.
  const expandedForPrint = new Set();
  window.addEventListener('beforeprint', () => {
    for (const fold of preview.querySelectorAll('.record-fold:not([open])')) {
      expandedForPrint.add(fold);
      fold.open = true;
    }
  });
  window.addEventListener('afterprint', () => {
    expandedForPrint.forEach((fold) => (fold.open = false));
    expandedForPrint.clear();
  });
  back.onclick = () => history.back();
  reader.addEventListener('click', (event) => {
    if (event.target.closest('a[href^="#file/"]') && current)
      trail.push({ id: current.id, scroll: reader.scrollTop });
  });
  const titleOf = (item) => tasks.get(item.key).title;
  function card(item) {
    const link = create('a', null, 'asset');
    link.href = linkFor(item);
    const cover = create('div', null, 'cover ' + item.group);
    const ext = extOf(item);
    if (item.review) cover.classList.add('report-cover');
    const badge = create('span', typeOf(item), 'badge');
    if (ext === 'png' || item.capture) {
      const img = create('img');
      img.alt = '';
      img.loading = 'lazy';
      img.src = root + (item.capture ? byID.get(item.capture).file : item.file);
      if (item.width < item.height) img.className = 'portrait';
      cover.append(img);
    } else {
      const label = create('span', item.label.replace(/^SP-\d+[\s·:—-]*/, '') || fileName(item));
      label.dir = 'auto';
      cover.append(label);
    }
    cover.append(badge);
    if (item.review) {
      const figure = create('span', null, 'mini-bars');
      for (let i = 0; i < 5; i++) figure.append(create('i'));
      figure.setAttribute('aria-hidden', 'true');
      cover.append(figure);
    }
    const meta = create('div', null, 'asset-meta');
    meta.append(create('bdi', item.key), create('span', t(groups[item.group])));
    const name = create('small', item.id.slice(6));
    name.dir = 'ltr';
    link.append(cover, meta, create('strong', titleOf(item)), name);
    return link;
  }
  function render() {
    const term = searchKey(search.value.trim());
    const matches = items.filter(
      (item) =>
        (group === 'all' || item.group === group) &&
        (!format.value || extOf(item) === format.value) &&
        item.search.includes(term)
    );
    const offset = page * size;
    list.replaceChildren(...matches.slice(offset, offset + size).map(card));
    if (!matches.length) {
      const reset = create('button', t('Reset filters'), 'inline');
      reset.onclick = () => {
        format.value = '';
        search.value = '';
        update();
      };
      const empty = create('div', null, 'empty');
      empty.append(create('p', t('No matching files.')), reset);
      list.append(empty);
    }
    $('#count').textContent =
      (matches.length
        ? number(offset + 1) + '–' + number(Math.min(offset + size, matches.length)) + ' / '
        : '') +
      number(matches.length) +
      ' ' +
      t('files');
    $('#prev').disabled = !page;
    $('#next').disabled = offset + size >= matches.length;
  }
  function update() {
    page = 0;
    render();
  }
  function move(delta) {
    page += delta;
    render();
    filters.scrollIntoView({ block: 'start' });
  }
  $('#prev').onclick = () => move(-1);
  $('#next').onclick = () => move(1);
  search.oninput = update;
  format.onchange = update;
  function openTask(key) {
    history.replaceState(null, '', '#' + key);
    reader.close();
    showTask(key);
  }
  async function open(item) {
    stop();
    $('#drawer').close();
    const previous = trail.at(-1)?.id === item.id ? trail.pop() : null;
    back.hidden = !trail.length;
    current = item;
    preview.replaceChildren();
    reader.scrollTop = 0;
    $('#file-title').textContent = item.review
      ? t('Test report') + ' · ' + titleOf(item)
      : item.label || item.id.slice(6);
    $('#file-task').textContent = item.key + ' · ' + t('View task') + ' ↗';
    $('#file-task').onclick = () => openTask(item.key);
    const url = root + item.file;
    const download = $('#download');
    download.href = url;
    download.download = item.id.replaceAll('/', '-') + (item.file.endsWith('.txt') ? '.txt' : '');
    $('#print-file').hidden = ['png', 'html'].includes(extOf(item));
    if (!reader.open) reader.showModal();
    const ext = extOf(item);
    if (ext === 'png' || ext === 'html') {
      const full = create('a', t('Open original size') + ' ↗', 'inline');
      full.href = url;
      full.target = '_blank';
      full.rel = 'noopener';
      const visual = create('div', null, 'visual');
      const frame = create(ext === 'png' ? 'img' : 'iframe');
      frame.title = item.label || fileName(item);
      if (ext === 'html') {
        frame.setAttribute('sandbox', '');
        visual.append(
          create('p', t('Read-only Pix export. Editing requires access to the original project.'))
        );
      } else frame.alt = frame.title;
      if (item.export || item.capture) {
        const other = create('a', t(item.export ? 'View Pix export' : 'View screenshot') + ' ↗', 'inline');
        other.href = linkFor(byID.get(item.export || item.capture));
        if (item.capture)
          visual.append(create('p', t('The archived screenshot preserves the project font.')));
        visual.append(other);
      }
      frame.style.aspectRatio = item.width + ' / ' + item.height;
      frame.style.maxWidth = item.width + 'px';
      frame.src = url;
      visual.append(full, frame);
      preview.append(visual);
      if (previous) reader.scrollTop = previous.scroll;
      return;
    }
    try {
      const res = await fetchFile(item.file + (ext === 'md' ? '.json' : ''));
      const content = await res.text();
      if (current !== item) return;
      const paper = renderRecord({
        item,
        ext,
        content,
        byID,
        title: titleOf(item),
        group: groups[item.group],
        reader,
      });
      preview.append(paper);
      if (previous) reader.scrollTop = previous.scroll;
    } catch {
      if (current === item) preview.textContent = t('File unavailable');
    }
  }
  reader.onclose = () => {
    if (reader.open) return;
    current = null;
    trail.length = 0;
    preview.replaceChildren();
    if (location.hash.startsWith('#file/')) {
      history.replaceState(null, '', origin);
      if (directFile) $('#artifacts').scrollIntoView();
    }
    directFile = false;
  };
  function selectSection(hash) {
    const next = sectionGroups.get(hash);
    if (group !== next) {
      search.value = '';
      format.value = '';
      group = next;
      page = 0;
    }
    for (const button of filters.children)
      button.setAttribute('aria-pressed', group === button.dataset.group);
    const reports = hash === sections.qa;
    $('#qa-reports').hidden = !reports;
    $('#artifact-files').hidden = reports;
    $('#artifact-files a[href="#testing"]').hidden = group !== 'qa';
    if (!reports) render();
  }
  function route(event) {
    const hash = location.hash;
    const from = event?.oldURL ? new URL(event.oldURL).hash : '';
    const selected = items.find((item) => linkFor(item) === hash);
    if (selected) {
      if (!reader.open) {
        directFile = !event;
        if (directFile) {
          origin = selected.group === 'qa' && !selected.review ? '#testing-files' : sections[selected.group];
          selectSection(origin);
        } else {
          origin =
            sectionGroups.has(from) || /^#(results|build|team|product)$/.test(from) ? from : sections[group];
        }
      }
      open(selected);
      return;
    }
    if (reader.open) reader.close();
    if (sectionGroups.has(hash)) {
      selectSection(hash);
      if (!from.startsWith('#file/')) {
        $('#artifacts').scrollIntoView();
      }
    }
  }
  const ready = fetchFile('catalog.json')
    .then((res) => res.json())
    .then((data) => {
      items = data
        .map((item) => {
          byID.set(item.id, item);
          item.key = item.id.split('/')[0];
          item.search = searchKey([item.id, item.label, titleOf(item), t(groups[item.group])].join(' '));
          return item;
        })
        .sort((a, b) => byFeature(a) - byFeature(b));
      const reports = collectReports(tickets, byID, agents);
      setupReports(reports, byID);
      for (const [id, title] of Object.entries(groups)) {
        const n = id === 'all' ? items.length : items.filter((i) => i.group === id).length;
        const button = create('button', t(title));
        button.dataset.group = id;
        button.append(create('span', number(n)));
        button.onclick = () => {
          history.replaceState(null, '', sections[id]);
          selectSection(sections[id]);
        };
        filters.append(button);
      }
      if (!sectionGroups.has(location.hash) && !items.some((item) => linkFor(item) === location.hash))
        selectSection(sections.all);
      window.addEventListener('hashchange', route);
      route();
    })
    .catch(() => {
      list.textContent = t('File unavailable');
    });
  async function attach(slot, key) {
    await ready;
    const docs = items.filter((item) => item.key === key);
    if (!docs.length) return;
    const summary = create('summary', t('All task files') + ' (' + number(docs.length) + ')');
    const details = create('details');
    details.append(summary);
    const row = (item) => {
      const link = create('a', null, 'file-link');
      link.href = linkFor(item);
      link.append(create('span', typeOf(item)), create('bdi', item.id.slice(6)));
      return link;
    };
    const final = docs.find((item) => item.review?.result === 'submitted');
    const highlights = docs
      .filter((item) => !item.review && ['md', 'html', 'png'].includes(extOf(item)))
      .slice(0, 3);
    if (final) highlights.unshift(final);
    for (const item of docs) details.append(row(item));
    slot.append(...highlights.map(row), details);
  }
  return { attach };
}
