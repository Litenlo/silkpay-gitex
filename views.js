function sectionHeading(label, icon, testId) {
  return withSilkIcon(node('h2', copy(label), 'section-heading', testId), icon);
}

function rows(items, display) {
  const list = node('ul');
  for (const item of items) {
    const row = node('li');
    row.append(display(item));
    list.append(row);
  }
  return list;
}

function linkedRow(label, value, route, testId) {
  const control = link(undefined, route, 'row-link', testId);
  control.append(node('span', label), node('bdi', value, 'row-value'));
  return control;
}

function accountsList(accounts) {
  return accounts.length
    ? rows(accounts, (entry) => {
        const row = link(undefined, `accounts/${encodeURIComponent(entry.id)}`, 'row-link', 'account-row');
        const identity = node('span', undefined, 'account-row-identity');
        identity.append(accountDisplayLabel(entry), accountIdentifier(entry));
        row.append(identity, node('bdi', money(entry.balanceFils), 'row-value'));
        return row;
      })
    : node('p', copy('No accounts yet.'), 'secondary', 'accounts-empty');
}

function activityLabel(entry) {
  if (entry.kind === 'murabaha') return 'Murabaha agreement';
  return (
    { debit: 'Sent transfer', credit: 'Received transfer', internal: 'Own-account transfer' }[
      entry.direction
    ] || 'Transfer'
  );
}

function activityRows(
  entries,
  empty = 'No activity yet.',
  routeFor = (entry) => `activity/${encodeURIComponent(entry.reference)}`
) {
  return entries.length
    ? rows(entries, (entry) => {
        const amount = liveFormat(() =>
          entry.kind === 'murabaha'
            ? translate('{amount} sale price', { amount: formatAED(entry.amountFils) })
            : formatAED(entry.amountFils)
        );
        const row = linkedRow(
          copy('{label} · {reference} · {date} UAE time', {
            label: copy(activityLabel(entry)),
            reference: entry.reference,
            date: liveFormat(() => dubaiTimestamp(entry.occurredAt)),
          }),
          amount,
          routeFor(entry),
          'activity-row'
        );
        row.dataset.reference = entry.reference;
        return row;
      })
    : node('p', copy(empty), 'secondary', 'activity-empty');
}

async function readHome(signal) {
  const results = await Promise.allSettled([
    request('/api/accounts', { signal }),
    request('/api/activity', { signal }),
  ]);
  // Do not render even a partial dashboard if either read reports an expired session.
  const expired = results.find((result) => result.status === 'rejected' && result.reason.status === 401);
  if (expired) throw expired.reason;
  return results.map((result) => (result.status === 'fulfilled' ? result.value : null));
}

function renderHome([overview, entries]) {
  const home = node('div', undefined, 'home', 'home');
  const balance = node('section', undefined, 'home-balance');
  const accounts = node('section', undefined, 'home-accounts panel');
  const activity = node('section', undefined, 'home-activity panel');
  const reload = () => routePage(true);
  const balanceCopy = node('div', undefined, 'home-balance-copy');
  balanceCopy.append(node('h1', copy('Available across your accounts')));
  if (overview) balanceCopy.append(node('strong', money(overview.totalFils), 'amount', 'home-balance'));
  else balanceCopy.append(unavailable('accounts', reload));
  const actions = node('div', undefined, 'home-actions');
  actions.append(
    link(copy('New transfer'), 'transfers', 'primary bank-action', 'home-new-transfer'),
    withSilkIcon(
      link(copy('Explore equipment financing'), 'equipment', 'text-link', 'nav-equipment'),
      'equipment'
    )
  );
  balance.append(balanceCopy, actions);
  accounts.append(withSilkIcon(node('h3', copy('Your accounts')), 'accounts'));
  if (overview) accounts.append(accountsList(overview.accounts));
  const accountActions = node('div', undefined, 'statement-actions home-account-actions');
  accountActions.append(
    link(copy('All accounts'), 'accounts', 'text-link', 'home-all-accounts'),
    link(copy('Monthly insights'), 'insights', 'text-link', 'nav-monthly-insights')
  );
  accounts.append(accountActions);
  const heading = node('h3');
  heading.append(
    withSilkIcon(link(copy('Recent activity'), 'activity', 'text-link', 'recent-activity'), 'activity')
  );
  activity.append(
    heading,
    entries
      ? activityRows(
          entries.slice(0, 3),
          'No activity yet. Posted transfers and agreements will appear here.'
        )
      : unavailable('activity', reload)
  );
  home.append(balance, accounts, activity);
  return home;
}

function renderAccounts(overview) {
  const totals = node('section', undefined, 'bank-emphasis accounts-balance');
  totals.append(
    sectionHeading('Accounts', 'accounts'),
    node('p', copy('Available across your accounts'), 'secondary'),
    node('strong', money(overview.totalFils), 'amount', 'accounts-balance')
  );
  const accounts = node('section', undefined, 'panel accounts-directory');
  accounts.append(node('h3', copy('Your accounts')), accountsList(overview.accounts));
  const layout = node('div', undefined, 'accounts-overview');
  layout.append(totals, accounts);
  return layout;
}

function detail(...children) {
  const panel = node('div', undefined, 'panel detail');
  panel.append(...children);
  return panel;
}

function searchField(testId, value) {
  const label = node('label', copy('Search activity'));
  const input = node('input', undefined, undefined, testId);
  input.type = 'search';
  input.name = 'q';
  input.maxLength = 120;
  input.value = value || '';
  label.append(input);
  return label;
}

function searchActivity(entries, query = '') {
  const terms = query.toLowerCase().trim().split(/\s+/).filter(Boolean);
  return entries.filter((entry) => {
    const text = [
      activityLabel(entry),
      translate(activityLabel(entry)),
      entry.reference,
      dubaiTimestamp(entry.occurredAt),
      money(entry.amountFils),
    ]
      .join(' ')
      .toLowerCase();
    return terms.every((term) => text.includes(term));
  });
}

function submitActivitySearch(form, route, target) {
  const query = new URLSearchParams(
    [...new FormData(form)].map(([key, value]) => [key, value.trim()]).filter(([, value]) => value)
  );
  const hash = '#' + route + (query.size ? '?' + query : '');
  if (location.hash === hash) routePage(target);
  else location.hash = hash;
}

function resultCount(entries, singular, plural, id) {
  const result = node(
    'p',
    copy(entries.length === 1 ? singular : plural, { count: entries.length }),
    'secondary',
    id
  );
  result.id = id;
  result.setAttribute('role', 'status');
  return result;
}

function renderActivity(entries, query) {
  const matches = searchActivity(entries, query);
  const form = node('form', undefined, 'statement-filters', 'activity-search-form');
  const apply = node('button', copy('Search'), 'primary', 'activity-search-apply');
  apply.type = 'submit';
  const actions = node('div', undefined, 'statement-actions');
  actions.append(apply);
  if (query) actions.append(link(copy('Clear search'), 'activity', 'text-link', 'activity-search-clear'));
  form.append(searchField('activity-search', query), actions);
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    submitActivitySearch(form, 'activity', '#activity-results');
  });
  const context = query ? '?' + new URLSearchParams({ q: query }) : '';
  const results = resultCount(matches, '{count} posted event.', '{count} posted events.', 'activity-results');
  let content;
  if (!entries.length) {
    const emptyHeading = withSilkIcon(node('h3', copy('No activity yet.')), 'activity');
    content = node('section', undefined, 'activity-empty-state state', 'activity-empty');
    content.append(
      emptyHeading,
      node('p', copy('Posted transfers and agreements will appear here.'), 'secondary'),
      link(copy('View accounts'), 'accounts', 'primary activity-empty-action', 'activity-empty-accounts')
    );
  } else {
    content = activityRows(
      matches,
      'No posted events match your search.',
      (entry) => 'activity/' + encodeURIComponent(entry.reference) + context
    );
  }
  const panel = detail(sectionHeading('Activity', 'activity'), form, results, content);
  panel.classList.add('activity-panel');
  return panel;
}

function statementForm(id, filters) {
  const controls = node('form', undefined, 'statement-filters', 'statement-filters');
  controls.append(searchField('statement-search', filters.get('q')));
  const from = node('input');
  const to = node('input');
  from.type = to.type = 'date';
  const direction = node('select');
  for (const [value, text] of [
    ['', 'All directions'],
    ['debit', 'Outgoing (debit)'],
    ['credit', 'Incoming (credit)'],
  ]) {
    const option = node('option', copy(text));
    option.value = value;
    direction.append(option);
  }
  for (const [key, text, control] of [
    ['from', 'From date', from],
    ['to', 'Through date', to],
    ['direction', 'Direction', direction],
  ]) {
    const label = node('label', copy(text));
    control.name = key;
    control.dataset.testid = `statement-${key}`;
    control.value = filters.get(key) || '';
    label.append(control);
    controls.append(label);
  }
  const actions = node('div', undefined, 'statement-actions');
  const apply = node('button', copy('Apply filters'), 'primary', 'statement-apply');
  apply.type = 'submit';
  actions.append(apply, link(copy('Clear filters'), `accounts/${id}`, 'text-link', 'statement-clear'));
  controls.append(actions);
  controls.addEventListener('submit', (event) => {
    event.preventDefault();
    if (from.value && to.value && from.valueAsNumber > to.valueAsNumber) {
      to.setCustomValidity(translate('The start date must be on or before the end date.'));
      to.reportValidity();
      return;
    }
    submitActivitySearch(controls, `accounts/${id}`, '#statement-results');
  });
  for (const date of [from, to]) date.addEventListener('input', () => to.setCustomValidity(''));
  return controls;
}

function statementCSVText(value) {
  // CSV quoting does not stop spreadsheet formula interpretation. Prefix text
  // that could become a formula, even after stripping leading whitespace.
  const safe =
    /^[\s\p{Cc}\p{Cf}]*[=+\-@＝＋－＠]/u.test(value) || /^[\t\r\n]/.test(value) ? "'" + value : value;
  return '"' + safe.replaceAll('"', '""') + '"';
}

function statementCSV(entries) {
  const records = ['Date and time (UAE),Reference,Description,Direction,Amount (AED)'];
  for (const entry of entries) {
    const fils = BigInt(entry.amountFils);
    const sign = entry.direction === 'debit' ? '-' : '+';
    const amount = sign + `${fils / 100n}.${String(fils % 100n).padStart(2, '0')}`;
    // Keep the API's UAE timestamp and emit only the trusted numeric amount unquoted.
    records.push(
      [entry.occurredAt, entry.reference, activityLabel(entry), entry.direction]
        .map(statementCSVText)
        .concat(amount)
        .join(',')
    );
  }
  return records.join('\r\n') + '\r\n';
}

function downloadStatementCSV(accountID, entries) {
  // The UTF-8 BOM helps spreadsheet apps open non-ASCII text without guessing.
  const blob = new Blob(['\uFEFF', statementCSV(entries)], { type: 'text/csv;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const download = document.createElement('a');
  download.href = url;
  download.download = `statement-${accountID.replace(/[^a-z0-9_-]/gi, '_')}.csv`;
  document.body.append(download);
  try {
    download.click();
  } finally {
    download.remove();
    // Allow the browser to pick up the blob before releasing it.
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
}

function renderAccount(entry, id, filters) {
  const matches = searchActivity(entry.activity, filters.get('q') || '');
  const empty = filters.size ? 'No posted movements match these filters.' : 'No posted movements yet.';
  const back =
    filters.get('via') === 'insights'
      ? link(copy('Back to monthly insights'), 'insights', 'text-link back', 'statement-back-to-insights')
      : link(copy('Back to accounts'), 'accounts', 'text-link back');
  const heading = node('h2', undefined, undefined, 'account-detail');
  const label = accountDisplayLabel(entry);
  heading.append(label);
  return detail(
    back,
    heading,
    accountIdentifier(entry, 'p', 'account-id'),
    nicknameEditor(entry, label),
    node('p', copy('Available balance'), 'secondary'),
    node('strong', money(entry.balanceFils), 'amount', 'account-balance'),
    node('h3', copy('Account statement')),
    node('p', copy('Dates are inclusive and use UAE time.'), 'secondary'),
    link(
      copy('Monthly insights'),
      `accounts/${id}/insights${filters.size ? `?${new URLSearchParams({ statement: filters })}` : ''}`,
      'text-link',
      'account-insights'
    ),
    statementForm(id, filters),
    resultCount(matches, '{count} posted movement.', '{count} posted movements.', 'statement-results'),
    button(copy('Download CSV'), () => downloadStatementCSV(entry.id, matches), 'statement-download-csv'),
    activityRows(matches, empty, (movement) => {
      const context = filters.size ? `?${new URLSearchParams({ filters: filters.toString() })}` : '';
      return `accounts/${id}/activity/${encodeURIComponent(movement.reference)}${context}`;
    })
  );
}

function renderEvent(entry, back) {
  const time = node(
    'time',
    copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(entry.occurredAt)) })
  );
  time.dateTime = entry.occurredAt;
  return detail(
    link(
      copy(back.startsWith('activity') ? 'Back to activity' : 'Back to statement'),
      back,
      'text-link back'
    ),
    node('h2', copy(activityLabel(entry)), undefined, 'activity-detail'),
    node('p', copy('Reference: {reference}', { reference: entry.reference })),
    time,
    node('p', copy(entry.kind === 'murabaha' ? 'Total sale price' : 'Transfer amount')),
    node('strong', money(entry.amountFils), 'amount'),
    ...(entry.kind === 'murabaha' ? [node('p', copy('No deposit account was debited.'), 'secondary')] : [])
  );
}
