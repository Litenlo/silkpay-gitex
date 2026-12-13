'use strict';

let selectedCustomerMonth;
const customerMonthPattern = /^[1-9]\d{3}-(0[1-9]|1[0-2])$/;

async function readCustomerInsights(signal) {
  const [{ currentMonth }, { accounts }] = await Promise.all([
    request('/api/insights/months', { signal }),
    request('/api/accounts', { signal }),
  ]);
  if (!customerMonthPattern.test(currentMonth)) throw new Error('Invalid service month');
  return { currentMonth, accounts, signal };
}

function customerMonthOptions(currentMonth) {
  const first = new Date(`${currentMonth}-01T00:00:00Z`);
  return Array.from({ length: 12 }, (_, offset) => {
    const date = new Date(first);
    date.setUTCMonth(date.getUTCMonth() - offset);
    return [date.toISOString().slice(0, 7), liveFormat(() => calendarMonth(date))];
  });
}

function validateCustomerTotals(data, month) {
  const end = new Date(`${month}-01T00:00:00Z`);
  end.setUTCMonth(end.getUTCMonth() + 1, 0);
  const { incomeFils, outgoingsFils, netFils, includedMovementCount } = data;
  if (
    data.month !== month ||
    data.currency !== 'AED' ||
    data.timeZone !== 'Asia/Dubai' ||
    data.fromDate !== `${month}-01` ||
    data.throughDate !== end.toISOString().slice(0, 10) ||
    ![incomeFils, outgoingsFils, netFils, includedMovementCount].every(Number.isSafeInteger) ||
    incomeFils < 0 ||
    outgoingsFils < 0 ||
    netFils !== incomeFils - outgoingsFils ||
    includedMovementCount < 0 ||
    (includedMovementCount === 0) !== (incomeFils === 0 && outgoingsFils === 0)
  ) {
    throw new Error('Invalid monthly totals');
  }
}

function renderCustomerTotals(data) {
  const totals = node('dl', undefined, 'customer-insight-totals', 'monthly-insights-totals');
  for (const [label, amount, testId] of [
    ['Income', data.incomeFils, 'monthly-insights-income'],
    ['Outgoings', data.outgoingsFils, 'monthly-insights-outgoings'],
    ['Net movement', data.netFils, 'monthly-insights-net'],
  ]) {
    const pair = node('div');
    const sign = label === 'Net movement' ? (amount > 0 ? '+' : '') : '';
    pair.append(
      node('dt', copy(label)),
      node(
        'dd',
        aedValue(amount, () => (silkPayLanguage !== 'en' ? sign : '')),
        amount < 0 ? 'insight-negative' : undefined,
        testId
      )
    );
    totals.append(pair);
  }
  return totals;
}

function customerStatementChooser(accounts, data) {
  const chooser = node('details', undefined, 'insight-statement-chooser');
  const summary = node(
    'summary',
    copy('View account statements'),
    'text-link',
    'monthly-insights-statements'
  );
  const query = new URLSearchParams({ from: data.fromDate, to: data.throughDate, via: 'insights' });
  chooser.append(
    summary,
    accounts.length
      ? rows(accounts, (account) =>
          link(
            account.nickname ?? demoLabel(account.id, account.name),
            `accounts/${encodeURIComponent(account.id)}?${query}`,
            'text-link',
            'monthly-insights-statement'
          )
        )
      : node('p', copy('No account statements yet.'), 'secondary')
  );
  return chooser;
}

function renderCustomerInsights({ currentMonth, accounts, signal }) {
  const panel = node('section', undefined, 'customer-insights', 'monthly-insights');
  const heading = node('h2', copy('Monthly insights'));
  const label = node('label', copy('Month'), 'customer-insight-month');
  const selector = node('select', undefined, undefined, 'monthly-insights-month');
  for (const [value, text] of customerMonthOptions(currentMonth)) {
    const option = node('option', text);
    option.value = value;
    selector.append(option);
  }
  selector.value = selectedCustomerMonth || currentMonth;
  if (!selector.value) selector.value = currentMonth;
  label.append(selector);
  const monthToDate = node('p', copy('Month to date'), 'secondary', 'monthly-insights-month-to-date');
  const status = node('p', undefined, 'secondary customer-insight-status');
  status.setAttribute('role', 'status');
  const results = node('div', undefined, 'customer-insight-results');
  const explanation = node(
    'p',
    copy(
      'Transfers between your own accounts appear on each account statement, but do not count as income or outgoings here.'
    ),
    'secondary',
    'monthly-insights-internal-note'
  );
  const statements = node('div');
  panel.append(
    link(copy('‹ Home'), 'home'),
    heading,
    node('p', copy('Across all your SilkPay deposit accounts'), 'secondary'),
    label,
    monthToDate,
    status,
    results,
    explanation,
    statements
  );

  let read;
  async function refresh() {
    read?.abort();
    const controller = new AbortController();
    read = controller;
    const activeSignal = AbortSignal.any([signal, controller.signal]);
    const month = selector.value;
    const monthName = liveFormat(() => calendarMonth(new Date(`${month}-01T00:00:00Z`)));
    selectedCustomerMonth = month;
    monthToDate.hidden = month !== currentMonth;
    results.replaceChildren();
    statements.replaceChildren();
    results.setAttribute('aria-busy', 'true');
    setDisplay(status, copy('Loading monthly insights…'));
    try {
      const data = await request(`/api/insights/monthly?${new URLSearchParams({ month })}`, {
        signal: activeSignal,
      });
      if (activeSignal.aborted) return;
      validateCustomerTotals(data, month);
      results.replaceChildren(renderCustomerTotals(data));
      if (data.includedMovementCount === 0)
        results.append(
          node(
            'p',
            copy('No money moved in or out of your SilkPay accounts this month.'),
            'secondary',
            'monthly-insights-empty'
          )
        );
      statements.replaceChildren(customerStatementChooser(accounts, data));
      setDisplay(status, copy('Showing monthly insights for {month}.', { month: monthName }));
    } catch (error) {
      if (activeSignal.aborted) return;
      if (error.status === 401) return showSignIn('Your session ended. Sign in again.', true);
      setDisplay(status, copy('Monthly insights unavailable for {month}.', { month: monthName }));
      results.replaceChildren(
        button(
          copy('Retry'),
          () => {
            selector.focus();
            refresh();
          },
          'monthly-insights-retry'
        )
      );
    } finally {
      if (!activeSignal.aborted) results.removeAttribute('aria-busy');
    }
  }
  selector.addEventListener('change', refresh);
  refresh();
  return panel;
}
