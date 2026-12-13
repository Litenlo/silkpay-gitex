import { base, lang, rtl, t, number } from './locale.js';
import { node, reportDate, reportLabel } from './reviews.js';

const labels = {
  passed: 'Passed',
  failed: 'Failed',
  not_run: 'Not run',
  blocked: 'Blocked',
  partial: 'Partial',
  incomplete: 'Incomplete',
};
const outcome = (record) =>
  record.status ?? (record.ok === true ? 'passed' : record.ok === false ? 'failed' : 'recorded');
const words = (value) =>
  String(value)
    .replace(/([a-z])([A-Z])/g, '$1 $2')
    .replace(/[_-]+/g, ' ')
    .replace(/^./, (x) => x.toUpperCase());
const shortName = (item) => item.id.split('/').pop();
const heading = (label, level = 2) => {
  const el = node('h' + level, t(label));
  el.dir = 'auto';
  return el;
};

function stamp(status) {
  const badge = node('span', labels[status] ? t(labels[status]) : String(status), 'result-mark');
  if (Object.hasOwn(labels, status)) badge.classList.add(status);
  return badge;
}

function table(headers, rows) {
  const wrapper = node('div', null, 'table-wrap');
  const grid = node('table');
  const head = grid.createTHead().insertRow();
  headers.forEach((key) => head.append(node('th', key)));
  const body = grid.createTBody();
  for (const cells of rows) {
    const row = body.insertRow();
    for (const text of cells) row.insertCell().textContent = text;
  }
  wrapper.append(grid);
  return wrapper;
}

// The published statements contain escaped quotes, commas and embedded newlines.
function csv(text) {
  const rows = [];
  let row = [],
    value = '',
    quoted = false;
  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (ch === '"' && quoted && text[i + 1] === '"') {
      value += '"';
      i++;
    } else if (ch === '"') quoted = !quoted;
    else if (!quoted && (ch === ',' || ch === '\n')) {
      row.push(value);
      value = '';
      if (ch === '\n') {
        rows.push(row);
        row = [];
      }
    } else value += ch;
  }
  if (value || row.length) rows.push([...row, value]);
  return table(rows.shift(), rows);
}

function codeBlock(content) {
  const listing = node('pre', null, 'listing');
  listing.tabIndex = 0;
  const tokens =
    /(\/\/.*$|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|\b(?:await|async|const|let|var|function|return|for|if|else|of|import|from|new|throw|try|catch|true|false|null|export)\b)/g;
  for (const line of content.trimEnd().split('\n')) {
    const row = node('span', null, 'code-line');
    for (const [i, part] of line.split(tokens).entries()) {
      if (i % 2 === 0) row.append(part);
      else
        row.append(
          node('span', part, part.startsWith('//') ? 'comment' : /^["']/.test(part) ? 'literal' : 'keyword')
        );
    }
    listing.append(row, '\n');
  }
  return listing;
}

function attributes(pairs) {
  const strip = node('dl', null, 'facts');
  for (const [label, value] of pairs) {
    if (!value) continue;
    const block = node('div');
    block.append(node('dt', t(label)), node('dd', value));
    strip.append(block);
  }
  strip.dir = rtl ? 'rtl' : 'ltr';
  strip.lang = lang;
  return strip;
}

function browserResults(checks) {
  const block = node('div', null, 'breakdown');
  const counts = new Map();
  for (const check of checks) {
    const status = outcome(check);
    counts.set(status, (counts.get(status) || 0) + 1);
  }
  const graph = node('div', null, 'split');
  graph.setAttribute('aria-hidden', 'true');
  const legend = node('div', null, 'legend');
  for (const [status, n] of counts) {
    const segment = node('i', null, status);
    segment.style.flexGrow = n;
    graph.append(segment);
    const label = stamp(status);
    label.append(node('b', number(n)));
    legend.append(label);
  }
  block.append(graph, legend);
  return block;
}

const partsOf = (data, keys) =>
  Object.fromEntries(Object.entries(data).filter(([key]) => !keys.includes(key)));
const filePattern = /[a-zA-Z0-9_./-]+\.(?:png|md|json|m?js|html|csv)(?:#[\w-]+)?/g;

export function renderRecord({ item, ext, content, byID, title, group, reader }) {
  const paper = node('article', null, 'paper document');
  paper.dir = 'ltr';
  paper.lang = 'en';
  const review = item.review;
  const source = review?.file || item;
  const dir = source.id.slice(0, source.id.lastIndexOf('/') + 1);
  const prefix = shortName(source).match(/^rework-\d+-/)?.[0] || '';
  const json = ext === 'json' ? JSON.parse(content) : null;
  const record = ext === 'md' ? JSON.parse(content).body : null;
  const script = ext === 'js';
  const walkthrough = Array.isArray(json) && json.length && json.every((row) => row?.action && row?.id);
  const type = review
    ? 'Test report'
    : script
      ? 'Script'
      : ext === 'csv'
        ? 'Data table'
        : walkthrough
          ? 'Test steps'
          : group;
  const brand = node('div', null, 'folio');
  const mark = node('img');
  mark.src = base + '/report/gryphon.svg';
  mark.alt = '';
  brand.append(mark, node('strong', 'SilkPay'), node('span', t(type)), node('bdi', item.key));
  paper.append(brand);

  function localFile(name) {
    const path = name.split('#')[0].replace(/^(\.\/|\/work\/|center-jobs\/)/, '');
    if (!path || path.includes('..')) return;
    if (path.startsWith('SP-')) return byID.get(path);
    // A rework file may refer to a file name that was later reused. Never
    // attach a newer run's evidence just because the basename is identical.
    if (prefix && !path.startsWith(prefix) && !source.originalEvidence?.includes(path))
      return byID.get(dir + prefix + path);
    return byID.get(dir + path);
  }
  function fileLink(file, label) {
    const link = node('a', label || shortName(file), 'document-link');
    link.href = '#file/' + file.id;
    return link;
  }
  function evidence(value) {
    const files = node('div', null, 'evidence');
    const names = Array.isArray(value)
      ? value
      : typeof value === 'string'
        ? value.split(/,\s+(?=[\w.-]+\.(?:png|md|json|m?js)\b)/)
        : [value];
    for (const name of names) {
      if (typeof name !== 'string') {
        files.append(detail(name));
        continue;
      }
      const target = localFile(name);
      if (name === shortName(source) + '#responsivePlanEvidence' && json?.responsivePlanEvidence) {
        const button = node('button', t('View comparison') + ' ↓', 'jump');
        button.onclick = () => jump(paper.querySelector('.comparison'));
        files.append(button);
      } else if (target && target !== source) {
        const link = fileLink(target, target.label || name);
        link.title = name;
        if (target.width && target.file.endsWith('.png')) {
          const image = node('img');
          image.alt = '';
          image.loading = 'lazy';
          image.src = base + '/report/library/' + target.file;
          link.prepend(image);
          link.classList.add('proof');
        }
        files.append(link);
      } else files.append(node('span', name));
    }
    return files;
  }
  function prose(text) {
    const p = node('p', null, 'record-text');
    const str = String(text);
    let at = 0;
    for (const m of str.matchAll(filePattern)) {
      const target = localFile(m[0]);
      if (!target || target === source) continue;
      p.append(str.slice(at, m.index), fileLink(target, m[0]));
      at = m.index + m[0].length;
    }
    p.append(str.slice(at));
    return p;
  }
  function detail(value, depth = 0) {
    if (value === null || typeof value !== 'object') return prose(value === null ? '—' : value);
    const entries = Object.entries(value);
    if (!entries.length) return node('small', t('No entries'));
    const array = Array.isArray(value);
    const fields = node(array ? 'ol' : 'dl', null, array ? 'data-items' : 'field-list');
    for (const [key, val] of entries) {
      const nested = val !== null && typeof val === 'object';
      const row = node(array ? 'li' : 'div');
      if (!array) row.append(node('dt', key === 'sha' ? 'SHA' : t(words(key))));
      const cell = array ? row : node('dd');
      const files = ['screenshot', 'evidence', 'screenshots', 'file', 'artifact', 'goEvidence'].includes(key);
      if (files && (!nested || Array.isArray(val))) cell.append(evidence(val));
      else if (nested && depth >= 1 && Object.keys(val).length > 3) {
        const group = node('details', null, 'record-fold');
        const summary = node('summary', val.name || val.id || val.check || t('More details'));
        group.append(summary, detail(val, depth + 1));
        cell.append(group);
      } else if (key === 'status' && typeof val === 'string' && Object.hasOwn(labels, val))
        cell.append(stamp(val));
      else cell.append(detail(val, depth + 1));
      if (!array) row.append(cell);
      fields.append(row);
    }
    return fields;
  }
  function block(label, body, cls = '') {
    const box = node('div', null, cls);
    box.append(heading(label), body);
    paper.append(box);
  }
  function jump(target) {
    if (!target) return;
    target.tabIndex = -1;
    target.focus({ preventScroll: true });
    reader.scrollTop +=
      target.getBoundingClientRect().top -
      reader.querySelector('.panel-top').getBoundingClientRect().bottom -
      12;
  }
  function related() {
    if (!review?.related.length) return;
    const strip = node('div', null, 'run-links');
    strip.append(node('b', t('Related reports')));
    for (const run of review.related) {
      strip.append(fileLink(run.file, number(run.index + 1) + ' · ' + reportLabel(run) + ' ↗'));
    }
    paper.append(strip);
  }
  function markdown() {
    const body = node('div', null, 'manuscript');
    // Escaped, reviewed HTML companions, never raw Markdown or file names.
    body.innerHTML = record;
    if (!body.querySelector('h1')) body.prepend(node('h1', item.label || shortName(item)));
    const main = body.querySelector('h1');
    paper.append(main);
    if (review) {
      paper.append(
        attributes([
          ['Reviewed by', review.reviewer],
          ['Tested build', record.match(/\b[a-f0-9]{40}\b/i)?.[0].slice(0, 10)],
          ['Recorded on', reportDate(review.end)],
        ])
      );
      related();
    }
    const headings = body.querySelectorAll('h2');
    if (headings.length > 2) {
      const contents = node('details', null, 'contents');
      contents.append(node('summary', t('Contents') + ' · ' + number(headings.length)));
      for (const [index, h] of headings.entries()) {
        const button = node('button', String(index + 1).padStart(2, '0') + '   ' + h.textContent);
        button.onclick = () => jump(h);
        contents.append(button);
      }
      paper.append(contents);
    }
    for (const link of body.querySelectorAll('a[href^="#file/"]')) {
      const image = byID.get(link.getAttribute('href').slice(6));
      if (image?.export) link.after(' · ', fileLink(byID.get(image.export), t('Pix export')));
    }
    for (const el of body.querySelectorAll('code:not(pre code)')) {
      const target = localFile(el.textContent);
      if (target && target !== item && !el.closest('a')) el.replaceWith(fileLink(target, el.textContent));
    }
    for (const grid of body.querySelectorAll('table')) {
      const wrap = node('div', null, 'table-wrap');
      grid.replaceWith(wrap);
      wrap.append(grid);
    }
    paper.append(body);
  }
  function qa(data) {
    const checks = data.browserChecks;
    const label = node('div', null, 'verdict');
    const build = node('bdi', data.sha.slice(0, 10));
    build.title = data.sha;
    label.append(node('span', reportLabel(review), 'outcome ' + review.result), build);
    const headline = node('h1', title);
    headline.dir = 'auto';
    paper.append(
      label,
      headline,
      attributes([
        ['Reviewed by', review.reviewer],
        ['Recorded on', reportDate(review.end)],
        ['Browser checks', number(checks.length)],
      ])
    );
    const caveat = review.result === 'submitted' && checks.some((check) => outcome(check) !== 'passed');
    if (caveat)
      paper.append(
        node(
          'p',
          t('Report submitted with partial, failed or unexecuted checks. See individual results below.'),
          'caution'
        )
      );
    const summary = data.summary || data.blocker || data.rehearsal || data.scope || review.summary;
    if (summary) paper.append(prose(summary));
    related();
    const results = node('div', null, 'case-list');
    results.append(browserResults(checks));
    for (const [i, row] of checks.entries()) {
      const box = node('div', null, 'test-case');
      const head = node('div', null, 'case-head');
      const title = node('h3', row.check ? t(row.check) : row.name || words(row.id || ''));
      title.dir = 'auto';
      head.append(node('span', String(i + 1).padStart(2, '0')), title, stamp(outcome(row)));
      box.append(head);
      const extras = partsOf(row, [
        'status',
        'ok',
        row.check ? 'check' : row.name ? 'name' : 'id',
        'evidence',
        'screenshot',
        'screenshots',
      ]);
      if (Object.keys(extras).length) box.append(detail(extras));
      for (const key of ['evidence', 'screenshot', 'screenshots'])
        if (row[key]) box.append(evidence(row[key]));
      results.append(box);
    }
    block('Browser results', results);
    const constraints = Object.fromEntries(
      Object.entries(data).filter(([key]) =>
        ['limitations', 'notRun', 'coverageNotes', 'interruptedAttempts', 'interruptions'].includes(key)
      )
    );
    if (Object.keys(constraints).length) block('Coverage notes', detail(constraints), 'bounds');
    if (data.independentJourneys) {
      const journeys = node('div', null, 'journey-cards');
      for (const row of data.independentJourneys) {
        const code = row.locale.split('-')[0];
        const link = fileLink(localFile('qa-journey-' + code + '.json'));
        const language = new Intl.DisplayNames([lang], { type: 'language' }).of(code);
        link.replaceChildren(
          node('strong', language + ' ↗'),
          node('small', row.locale + ' · ' + row.direction.toUpperCase()),
          stamp(row.passed ? 'passed' : 'failed')
        );
        journeys.append(link);
      }
      block('Language checks', journeys);
      if (
        data.independentJourneys.every(
          (row) => row.checks.join(' ') === data.independentJourneys[0].checks.join(' ')
        )
      ) {
        paper.append(prose(data.independentJourneys[0].checks.join(' ')));
      } else paper.append(detail(data.independentJourneys));
    }
    if (data.responsivePlanEvidence) {
      const matrix = data.responsivePlanEvidence.checks;
      const comparison = table(
        ['Language', 'Direction', 'Mobile cards', 'Desktop matrix'].map(t),
        matrix.map((row) => [
          row.locale.toUpperCase(),
          row.direction.toUpperCase(),
          row.mobileCards,
          t(row.desktopMatrix ? 'Yes' : 'No'),
        ])
      );
      block('Plan comparison', comparison, 'comparison');
      paper.append(evidence('qa-responsive-plan-rehearsal.json'));
    }
    if (data.screenshots) block('Screenshots', evidence(data.screenshots));
    const automation = node('div');
    for (const key of ['goChecks', 'automatedChecks', 'go'])
      if (data[key]) automation.append(detail(data[key]));
    if (data.goEvidence) automation.append(evidence(data.goEvidence));
    if (automation.childElementCount) block('Build and automated tests', automation);
    const remaining = partsOf(data, [
      'ok',
      'sha',
      'browserChecks',
      'goChecks',
      'automatedChecks',
      'go',
      'goEvidence',
      'independentJourneys',
      'screenshots',
      'responsivePlanEvidence',
      ...Object.keys(constraints),
    ]);
    for (const key of ['summary', 'blocker', 'rehearsal', 'scope'])
      if (remaining[key] === summary) delete remaining[key];
    if (Object.keys(remaining).length) block('Other findings', detail(remaining));
  }
  function structured(data) {
    const name = item.label || shortName(item);
    paper.append(node('h1', name));
    if (typeof data?.passed === 'boolean') paper.append(stamp(data.passed ? 'passed' : 'failed'));
    if (data?.summary) paper.append(prose(data.summary));
    if (Array.isArray(data?.files) && data.files.length) {
      const links = node('div', null, 'attachments-grid');
      for (const entry of data.files) {
        const path = typeof entry === 'string' ? entry : entry.name;
        const target = path && localFile(path);
        if (target) links.append(fileLink(target, entry.label || path));
        else links.append(detail(entry));
      }
      block('Included files', links);
    }
    if (walkthrough) {
      const steps = node('ol', null, 'steps');
      for (const row of data) {
        const step = node('li');
        step.append(node('b', words(row.action)), node('code', row.id));
        const values = partsOf(row, ['action', 'id']);
        if (Object.keys(values).length) step.append(detail(values));
        steps.append(step);
      }
      paper.append(steps);
    } else {
      const dataView = Array.isArray(data)
        ? data
        : partsOf(data, ['summary', ...(Array.isArray(data?.files) ? ['files'] : [])]);
      if (Object.keys(dataView).length) block('File details', detail(dataView));
    }
  }
  if (record !== null) markdown();
  else if (review) qa(json);
  else if (ext === 'json') structured(json);
  else {
    paper.append(node('h1', item.label || shortName(item)));
    paper.append(script ? codeBlock(content) : csv(content));
  }
  if (ext === 'json' || ext === 'csv') {
    const raw = node('details', null, 'source-record');
    raw.append(node('summary', t('Source data') + ' · ' + ext.toUpperCase()), node('pre', content, 'raw'));
    paper.append(raw);
  }
  return paper;
}
