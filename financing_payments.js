const paymentStates = { upcoming: 'Upcoming', unsettled: 'Unsettled', settled: 'Settled' };
let paymentsReturn;

function paymentsPath(reference) {
  return `equipment/payments/${encodeURIComponent(reference)}`;
}

function paymentProgress({ reference, offer, settlementSummary: summary }) {
  const schedule = offer?.installments;
  if (
    !reference ||
    offer.currency !== 'AED' ||
    summary?.currency !== 'AED' ||
    !Array.isArray(schedule) ||
    !schedule.length ||
    !Array.isArray(summary.installments) ||
    schedule.length !== summary.installments.length
  )
    throw new Error('Invalid payment schedule');
  const bySequence = new Map(summary.installments.map((item) => [item.sequence, item]));
  const seen = new Set();
  let scheduled = 0;
  let settledFils = 0;
  const items = schedule.map((item) => {
    const progress = bySequence.get(item.sequence);
    if (
      !Number.isSafeInteger(item.sequence) ||
      item.sequence < 1 ||
      seen.has(item.sequence) ||
      !/^\d{4}-\d{2}-\d{2}$/.test(item.dueDate) ||
      !Number.isSafeInteger(item.amountFils) ||
      item.amountFils <= 0 ||
      !progress ||
      !Object.hasOwn(paymentStates, progress.state)
    )
      throw new Error('Invalid payment instalment');
    seen.add(item.sequence);
    scheduled += item.amountFils;
    const settlement = progress.settlement;
    if (progress.state === 'settled') {
      if (
        !settlement?.reference ||
        settlement.amountFils !== item.amountFils ||
        !Number.isFinite(Date.parse(settlement.recordedAt))
      ) {
        throw new Error('Invalid settlement');
      }
      settledFils += item.amountFils;
    } else if (settlement !== null) throw new Error('Unexpected settlement');
    return { ...item, state: progress.state, settlement };
  });
  if (
    !Number.isSafeInteger(scheduled) ||
    scheduled !== offer.totalFils ||
    scheduled !== summary.scheduledFils ||
    settledFils !== summary.settledFils ||
    scheduled - settledFils !== summary.remainingFils
  )
    throw new Error('Invalid payment totals');
  items.sort((a, b) => a.dueDate.localeCompare(b.dueDate) || a.sequence - b.sequence);
  return {
    items,
    remaining: summary.remainingFils,
    next: items.find((item) => item.state === 'upcoming'),
    settled: items.filter((item) => item.state === 'settled').length,
    unsettled: items.filter((item) => item.state === 'unsettled').length,
  };
}

function paymentDate(value) {
  const time = node('time', dueDateCopy(value));
  time.dateTime = value;
  return time;
}

function paymentSchedule(items) {
  const heading = node('div', undefined, 'payment-grid payment-column-headings');
  heading.setAttribute('aria-hidden', 'true');
  for (const caption of ['Instalment', 'Due date (UAE)', 'Amount', 'Status'])
    heading.append(node('strong', copy(caption)));
  const list = rows(items, (item) => {
    const row = node('div', undefined, 'payment-grid', `payment-instalment-${item.sequence}`);
    const state = node('div');
    state.append(node('strong', copy(paymentStates[item.state]), `payment-state payment-${item.state}`));
    if (item.settlement) {
      state.append(
        node('small', copy('Settlement {reference}', { reference: item.settlement.reference }), 'secondary')
      );
      const recorded = node(
        'time',
        copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(item.settlement.recordedAt)) }),
        'secondary'
      );
      recorded.dateTime = item.settlement.recordedAt;
      state.append(recorded);
    }
    row.append(
      node('strong', copy('Instalment {number}', { number: item.sequence })),
      paymentDate(item.dueDate),
      node('span', money(item.amountFils)),
      state
    );
    return row;
  });
  list.className = 'payment-schedule';
  return [node('h3', copy('Instalment schedule (UAE dates)')), heading, list];
}

function renderPayments(agreement) {
  const panel = detail(
    link(copy('Back to equipment'), 'equipment', 'text-link back'),
    node('h2', copy('Financing payments'), undefined, 'financing-payments-heading'),
    node('p', copy('Synthetic demo · Read-only instalment progress.'), 'secondary')
  );
  panel.classList.add('financing-payments');
  if (!agreement) {
    panel.append(node('p', copy('No accepted agreements yet.'), 'secondary', 'payments-empty'));
    return panel;
  }
  const { reference } = agreement;
  const selection = node('div', undefined, 'statement-actions');
  selection.append(
    link(copy('Choose an agreement'), 'agreements?view=payments', 'text-link', 'payments-choose-agreement')
  );
  const open = link(
    copy('Open saved agreement'),
    `${agreementPath(reference)}?via=payments`,
    'text-link',
    'payments-open-agreement'
  );
  selection.append(
    link(
      copy('Financing help'),
      `${servicingPath(reference)}?via=payments`,
      'text-link',
      'payments-servicing'
    )
  );
  open.dataset.reference = reference;
  open.addEventListener('click', () => {
    paymentsReturn = { reference, scroll: window.scrollY };
  });
  const content = node('section', undefined, 'payment-content');
  const feedback = node('p', copy(''), 'payment-feedback', 'payments-feedback');
  feedback.setAttribute('role', 'status');
  const page = currentRead;
  let busy = false;
  const refresh = button(
    copy('Refresh payments'),
    async () => {
      if (busy) return;
      const route = location.hash;
      const active = () =>
        panel.isConnected && currentRead === page && location.hash === route && !signOut.disabled;
      busy = true;
      refresh.setAttribute('aria-disabled', 'true');
      content.hidden = true;
      setDisplay(feedback, copy('Refreshing instalments…'));
      try {
        const data = await readPaymentAgreement(reference, page.signal);
        if (active()) setDisplay(feedback, copy('Payments updated. {summary}', { summary: update(data) }));
      } catch (error) {
        if (!active()) return;
        if (error.status === 401) showSignIn('Your session ended. Sign in again.', true);
        else {
          setDisplay(feedback, copy('Payments unavailable. Use Retry to check this agreement again.'));
          setDisplay(refresh, copy('Retry'));
        }
      } finally {
        busy = false;
        refresh.removeAttribute('aria-disabled');
      }
    },
    'payments-refresh'
  );
  const estimate = link(
    copy('View early-settlement estimate'),
    earlySettlementPath(reference),
    'text-link',
    'payments-open-estimate'
  );
  estimate.dataset.reference = reference;
  estimate.addEventListener('click', () => {
    estimateReturn = { reference, scroll: window.scrollY };
  });
  selection.append(open, estimate, refresh);
  panel.append(
    node(
      'p',
      copy('{label} · {reference}', {
        label: demoLabel(agreement.offer.assetId, agreement.offer.assetName),
        reference,
      }),
      'transfer-reference',
      'payments-reference'
    ),
    selection,
    feedback,
    content
  );
  update(agreement);
  // Use the pending page controller so old selection/session responses cannot update this panel.
  function update(data) {
    const { remaining, next, items, settled, unsettled } = paymentProgress(data);
    const totals = node('dl', undefined, 'payment-totals');
    const metric = (title, value, testId) => {
      const group = node('div');
      const amount = node('dd', undefined, undefined, testId);
      if (value instanceof Node) amount.append(value);
      else setDisplay(amount, value);
      group.append(node('dt', title), amount);
      return group;
    };
    const nextText = next
      ? dueDateCopy(next.dueDate)
      : copy(settled === items.length ? 'All instalments settled' : 'No upcoming instalments');
    totals.append(
      metric(copy('Remaining scheduled amount'), money(remaining), 'payments-remaining'),
      metric(copy('Next due'), next ? paymentDate(next.dueDate) : nextText, 'payments-next-due')
    );
    const completed = copy('{settled} of {total} instalments settled', { settled, total: items.length });
    content.replaceChildren(totals, node('p', completed, 'secondary', 'payments-settled-count'));
    if (unsettled)
      content.append(
        node(
          'p',
          copy('{count} due and unsettled', { count: unsettled }),
          'warning',
          'payments-unsettled-count'
        )
      );
    content.append(...paymentSchedule(items));
    content.hidden = false;
    setDisplay(refresh, copy('Refresh payments'));
    return copy('{remaining} remaining. {completed}. {next}.', {
      remaining: money(remaining),
      completed,
      next: next ? copy('Next due: {date}', { date: nextText }) : nextText,
    });
  }
  return panel;
}

async function readPaymentAgreement(reference, signal) {
  const agreement = await request(`/api/murabaha/${agreementPath(reference)}`, { signal });
  if (agreement.reference !== reference) throw new Error('Unexpected financing agreement');
  return agreement;
}

function loadPayments(reference, focus, returning) {
  return loadPage(
    async (signal) => {
      if (reference) return readPaymentAgreement(reference, signal);
      const { agreements } = await request('/api/murabaha/agreements', { signal });
      return agreements.length ? readPaymentAgreement(agreements[0].reference, signal) : null;
    },
    renderPayments,
    'financing payments',
    returning
      ? () => {
          if (returning === 'servicing') return focusContent('[data-testid="payments-servicing"]');
          const estimate = returning === 'estimate';
          const open = view.querySelector(
            estimate ? '[data-testid="payments-open-estimate"]' : '[data-testid="payments-open-agreement"]'
          );
          const saved = estimate ? estimateReturn : paymentsReturn;
          if (estimate) estimateReturn = undefined;
          else paymentsReturn = undefined;
          if (!open) return focusContent();
          open.focus({ preventScroll: true });
          if (saved?.reference === open.dataset.reference) window.scrollTo(0, saved.scroll);
          else open.scrollIntoView({ block: 'nearest' });
        }
      : focus,
    () =>
      detail(
        node('h2', copy('Financing payments unavailable'), undefined, 'payments-unavailable'),
        button(copy('Retry'), () => loadPayments(reference, true, false), 'payments-retry'),
        link(copy('Choose an agreement'), 'agreements?view=payments')
      )
  );
}
