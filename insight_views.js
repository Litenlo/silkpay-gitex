'use strict';

const insightMoneyFields = new Set(['incomingFils', 'outgoingFils', 'netFils']);

function parseInsightMoney(key, value, context) {
  if (!insightMoneyFields.has(key)) return value;
  // Read the original JSON integer when a monthly sum exceeds Number precision.
  if (context?.source && /^-?\d+$/.test(context.source)) return BigInt(context.source);
  if (Number.isSafeInteger(value)) return BigInt(value);
  throw new Error('Monthly AED total cannot be displayed exactly.');
}

function insightMoney(fils) {
  return aedValue(fils);
}

function renderMonthlyInsights(data, accountRoute, params) {
  const statement = params.get('statement');
  const back = accountRoute + (statement ? `?${statement}` : '');
  const form = node('form', undefined, 'statement-filters');
  const label = node('label', copy('Month (UAE time, YYYY-MM)'));
  const month = node('input', undefined, undefined, 'insights-month');
  month.required = true;
  month.maxLength = 7;
  month.pattern = '[0-9]{4}-(0[1-9]|1[0-2])';
  month.value = data.month;
  label.append(month);
  const apply = node('button', copy('View month'), 'primary', 'insights-apply');
  apply.type = 'submit';
  const actions = node('div', undefined, 'statement-actions');
  actions.append(apply);
  form.append(label, actions);
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    const query = new URLSearchParams({ month: month.value });
    if (statement) query.set('statement', statement);
    const hash = `#${accountRoute}/insights?${query}`;
    if (location.hash === hash) routePage('#monthly-totals');
    else location.hash = hash;
  });

  const totalsHeading = node(
    'h3',
    copy('Posted totals for {month}', {
      month: liveFormat(() =>
        silkPayLanguage === 'fr' ? calendarMonth(new Date(`${data.month}-01T00:00:00Z`)) : data.month
      ),
    })
  );
  totalsHeading.id = 'monthly-totals';
  const totals = node('dl', undefined, 'transfer-terms', 'insights-totals');
  for (const [label, value, id] of [
    ['Incoming', data.incomingFils, 'insights-incoming'],
    ['Outgoing', data.outgoingFils, 'insights-outgoing'],
    ['Net movement', data.netFils, 'insights-net'],
  ]) {
    totals.append(node('dt', copy(label)), node('dd', insightMoney(value), undefined, id));
  }
  const panel = detail(
    link(copy('Back to statement'), back, 'text-link back'),
    node('h2', copy('Monthly insights')),
    node(
      'p',
      copy('{label} · {reference}', {
        label: demoLabel(data.accountId, data.accountName),
        reference: data.accountId,
      }),
      'secondary'
    ),
    form,
    totalsHeading,
    totals
  );
  if (data.incomingFils === 0n && data.outgoingFils === 0n) {
    panel.append(
      node('p', copy('No posted movements in this UAE calendar month.'), 'secondary', 'insights-empty')
    );
  }
  return panel;
}
