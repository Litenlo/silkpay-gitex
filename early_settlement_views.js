function earlySettlementPath(reference) {
  return `${paymentsPath(reference)}/estimate`;
}

let estimateReturn;

function estimateField(label, value, testId) {
  const group = node('div');
  const description = node('dd', undefined, undefined, testId);
  description.append(value);
  group.append(node('dt', copy(label)), description);
  return group;
}

function renderPaymentEstimate(data) {
  const { earlySettlementEstimate: estimate, settlementSummary, offerVersion, offer, reference } = data;
  const { settled, items } = paymentProgress(data);
  if (
    data.status !== 'active' ||
    typeof offer.assetName !== 'string' ||
    !offer.assetName.trim() ||
    estimate?.currency !== 'AED' ||
    !Number.isSafeInteger(offerVersion) ||
    offerVersion < 1 ||
    estimate.offerVersion !== offerVersion ||
    offer.offerVersion !== offerVersion ||
    estimate.previouslySettledFils !== settlementSummary.settledFils ||
    estimate.outstandingFils !== settlementSummary.remainingFils ||
    typeof estimate.calculatedAt !== 'string' ||
    !Number.isFinite(Date.parse(estimate.calculatedAt))
  ) {
    throw new Error('Invalid early-settlement estimate');
  }

  const agreement = node(
    'p',
    copy('Accepted agreement: {asset} · Offer version {version}', {
      asset: `\u2068${offer.assetName}\u2069`,
      version: liveFormat(() => currentFormats().numeric.format(offerVersion)),
    }),
    'secondary',
    'estimate-agreement'
  );
  const card = node('section', undefined, 'estimate-card', 'estimate-details');
  const balance = node('dl', undefined, 'estimate-balance');
  balance.append(
    estimateField('Outstanding balance', node('bdi', money(estimate.outstandingFils)), 'estimate-outstanding')
  );
  const state =
    settled === items.length
      ? 'All instalments settled'
      : settled
        ? 'Partially settled'
        : 'No payments recorded';
  const status = copy('{state} · {progress}', {
    state: copy(state),
    progress: copy('{settled} of {total} instalments settled', {
      settled: liveFormat(() => currentFormats().numeric.format(settled)),
      total: liveFormat(() => currentFormats().numeric.format(items.length)),
    }),
  });
  const date = node(
    'time',
    copy('{date} UAE time', {
      date: liveFormat(() => `\u2068${dubaiTimestamp(estimate.calculatedAt)}\u2069`),
    })
  );
  date.dateTime = estimate.calculatedAt;
  const facts = node('dl', undefined, 'estimate-facts');
  const canonicalReference = node('bdi', reference);
  canonicalReference.dir = 'ltr';
  facts.append(
    estimateField('Paid amount', node('bdi', money(estimate.previouslySettledFils)), 'estimate-paid'),
    estimateField('Agreement reference', canonicalReference, 'estimate-reference'),
    estimateField('Calculation date', date, 'estimate-calculated-at')
  );
  card.append(balance, node('p', status, 'estimate-status', 'estimate-status'), facts);
  return [
    agreement,
    card,
    node(
      'p',
      copy(
        'For information only. This synthetic estimate does not initiate a payment and does not include a fee or rebate.'
      ),
      'estimate-disclosure'
    ),
  ];
}

async function loadPaymentEstimate(reference, focus) {
  currentRead?.abort();
  const controller = new AbortController();
  currentRead = controller;
  view.removeAttribute('aria-busy');
  const route = location.hash;
  const active = () => currentRead === controller && location.hash === route && !signOut.disabled;
  const back = link(
    copy('Back to payment schedule'),
    reference ? paymentsPath(reference) : 'equipment/payments',
    'text-link back',
    'estimate-back'
  );
  const heading = node('h2', copy('Early-settlement estimate'), undefined, 'estimate-heading');
  const status = node('p', copy('Loading estimate…'), 'secondary', 'estimate-feedback');
  status.setAttribute('role', 'status');
  const content = node('div');
  const panel = detail(
    back,
    node('p', copy('Synthetic estimate'), 'warning estimate-kicker', 'estimate-synthetic'),
    heading,
    status,
    content
  );
  panel.classList.add('payment-estimate');
  view.replaceChildren(panel);
  if (focus) focusContent('[data-testid="estimate-heading"]');
  try {
    if (!reference) throw new Error('Missing agreement reference');
    const data = await readPaymentAgreement(reference, controller.signal);
    if (!active()) return;
    content.replaceChildren(...renderPaymentEstimate(data));
    setDisplay(status, '');
  } catch (error) {
    if (!active()) return;
    if (error.status === 401) {
      showSignIn('Your session ended. Sign in again.', true);
      return;
    }
    setDisplay(status, copy('Estimate unavailable'));
    if (reference && error.status !== 404) {
      content.append(button(copy('Retry'), () => loadPaymentEstimate(reference, true), 'estimate-retry'));
    }
  }
}
