function agreementPath(reference) {
  return `agreements/${encodeURIComponent(reference)}`;
}

function renderOfferTerms(offer, progress) {
  const section = node('section', undefined, 'financing-terms');
  const terms = node('dl', undefined, 'transfer-terms');
  for (const [label, value] of [
    [
      'Asset',
      copy('{label} · {reference}', {
        label: demoLabel(offer.assetId, offer.assetName),
        reference: offer.assetId,
      }),
    ],
    ['Offer version', String(offer.offerVersion)],
    ['Currency', offer.currency],
    ['Acquisition cost', money(offer.costFils)],
    ['Permitted expense', money(offer.permittedExpenseFils)],
    ['Fixed markup', money(offer.markupFils)],
    ['Total sale price', money(offer.totalFils)],
    ['Upfront payment', money(offer.upfrontFils)],
    ['Start date (UAE)', dueDateCopy(offer.startDate)],
    ['Issued (UAE)', liveFormat(() => dubaiTimestamp(offer.issuedAt))],
    ['Expires (UAE)', liveFormat(() => dubaiTimestamp(offer.expiresAt))],
  ])
    terms.append(node('dt', copy(label)), node('dd', value));
  const schedule = node('ol', undefined, 'agreement-schedule', 'offer-installments');
  const states = { upcoming: 'Upcoming', unsettled: 'Unsettled', settled: 'Settled' };
  for (const [index, item] of offer.installments.entries()) {
    const row = node('li');
    const line = node('div', undefined, 'installment-line');
    const due = node('time', dueDateCopy(item.dueDate));
    due.dateTime = item.dueDate;
    line.append(due, node('strong', money(item.amountFils)));
    row.append(line);
    if (progress) {
      const entry = progress[index];
      if (
        entry?.sequence !== item.sequence ||
        !Object.hasOwn(states, entry.state) ||
        (entry.state === 'settled'
          ? entry.settlement?.amountFils !== item.amountFils
          : entry.settlement !== null)
      ) {
        throw new Error('Invalid installment status');
      }
      row.dataset.testid = 'installment-status';
      line.append(node('span', copy(states[entry.state]), 'secondary'));
      if (entry.settlement) {
        const { reference, recordedAt } = entry.settlement;
        const recorded = node(
          'p',
          copy('Synthetic settlement {reference} · {date} UAE time', {
            reference,
            date: liveFormat(() => dubaiTimestamp(recordedAt)),
          }),
          'secondary'
        );
        row.append(recorded);
      }
    }
    schedule.append(row);
  }
  section.append(terms, node('h3', copy('Installment schedule (UAE dates)')), schedule);
  return section;
}

const replaceableOffers = new Set(['not_issued', 'expired', 'withdrawn', 'superseded']);

function offerStatusCopy(state) {
  const messages = {
    not_issued: 'A firm offer has not been issued for this application.',
    expired: 'This offer has expired.',
    withdrawn: 'This offer has been withdrawn.',
    superseded: 'This offer has been superseded.',
    not_yet_valid: 'This offer is not yet available. Check again later.',
    awaiting_possession: 'A firm offer is not available until simulated bank possession is recorded.',
  };
  return Object.hasOwn(messages, state) ? messages[state] : 'There is no available firm offer.';
}

function renderFirmOffer(result, draft) {
  const panel = detail(
    link(
      copy('Back to application status'),
      `equipment/drafts/${draft}`,
      'text-link back',
      'offer-back-status'
    ),
    node('h2', copy('Firm murabaha offer'), undefined, 'firm-offer-heading'),
    node('p', copy('Synthetic demo only. This offer is non-binding.'), 'warning')
  );
  panel.classList.add('financing-offer');
  const endpoint = `/api/murabaha/drafts/${draft}/offer`;
  const feedback = financingFeedback();
  const reload = () => routePage(true);
  const recover = () => button(copy('Check saved offer status'), reload, 'offer-check-status');
  if (result.state === 'accepted') {
    panel.append(
      node(
        'p',
        copy('Agreement reference: {reference}', { reference: result.agreementReference }),
        'transfer-reference',
        'offer-agreement-reference'
      ),
      link(
        copy('Open agreement'),
        agreementPath(result.agreementReference),
        'text-link',
        'offer-open-agreement'
      )
    );
  } else if (result.state === 'available') {
    const offer = result.offer;
    const accept = button(
      copy('Accept offer version {version}', { version: offer.offerVersion }),
      () =>
        financingAction(
          panel,
          accept,
          feedback,
          'Accepting offer…',
          (signal) => financingPost(`${endpoint}/accept`, signal, { offerVersion: offer.offerVersion }),
          (agreement) => {
            location.hash = `#${agreementPath(agreement.reference)}`;
          },
          recover
        ),
      'accept-offer'
    );
    accept.className = 'primary';
    panel.append(
      node('p', demoLabel(offer.assetId, offer.assetName), 'financing-asset'),
      node(
        'strong',
        copy('{amount} total', { amount: money(offer.totalFils) }),
        'amount',
        'firm-offer-total'
      ),
      renderOfferTerms(offer),
      node(
        'p',
        copy(
          'Accepting version {version} creates a demo agreement for these exact terms. No deposit account will be debited.',
          { version: offer.offerVersion }
        ),
        'secondary'
      ),
      accept
    );
  } else {
    panel.append(node('p', copy(offerStatusCopy(result.state)), undefined, 'firm-offer-unavailable'));
    if (replaceableOffers.has(result.state)) {
      const simulator = node('section', undefined, 'financing-simulator financing-reissue');
      const issue = button(
        copy('Simulate issuing a firm offer'),
        () =>
          financingAction(
            panel,
            issue,
            feedback,
            'Issuing offer…',
            (signal) => financingPost(`${endpoint}/issue`, signal),
            reload,
            recover
          ),
        'issue-offer'
      );
      simulator.append(
        node('h3', copy('Simulated bank actions')),
        node('p', copy('Demo only. Any new version must be reviewed before acceptance.'), 'secondary'),
        issue
      );
      panel.append(simulator);
    } else if (result.state !== 'awaiting_possession') panel.append(recover());
  }
  panel.append(feedback);
  return panel;
}

let archiveReturn;

function restoreArchiveRow(reference) {
  const saved = archiveReturn;
  archiveReturn = undefined;
  const control = Array.from(view.querySelectorAll('.archive-open')).find(
    (item) => item.dataset.reference === reference
  );
  if (!control) return focusContent('#agreement-archive-heading');
  if (saved?.reference === reference) window.scrollTo(0, saved.scrollY);
  control.focus({ preventScroll: true });
  control.scrollIntoView({ block: 'nearest' });
}

function renderArchiveRow({ reference, offer, offerVersion, acceptedAt }) {
  const identity = node('div', undefined, 'archive-identity');
  identity.append(
    node('h3', demoLabel(offer.assetId, offer.assetName)),
    node('p', reference, 'transfer-reference', 'archive-reference'),
    node('p', copy('Version {version}', { version: offerVersion }), 'secondary', 'archive-version')
  );
  const date = node('div', undefined, 'archive-date');
  const time = node(
    'time',
    copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(acceptedAt)) }),
    undefined,
    'archive-accepted-at'
  );
  time.dateTime = acceptedAt;
  date.append(node('span', copy('Accepted'), 'secondary'), time);
  const open = link(
    copy('Open'),
    `${agreementPath(reference)}?via=archive`,
    'primary financing-action-link archive-open',
    'murabaha-agreement-row'
  );
  setDisplay(open, copy('Open agreement {reference}', { reference }), 'aria-label');
  open.dataset.reference = reference;
  open.addEventListener('click', () => {
    archiveReturn = { reference, scrollY: window.scrollY };
  });
  const row = node('li', undefined, 'archive-row', 'agreement-archive-row');
  row.append(identity, date, open);
  return row;
}

function renderAgreements({ agreements }, choosePayments = false) {
  const back = link(copy('Back to financing'), 'equipment', 'text-link back', 'archive-back-financing');
  if (choosePayments)
    return detail(
      back,
      node('h2', copy('Choose an agreement')),
      agreements.length
        ? rows(agreements, (item) =>
            linkedRow(
              copy('{label} · {reference}', {
                label: demoLabel(item.offer.assetId, item.offer.assetName),
                reference: item.reference,
              }),
              money(item.offer.totalFils),
              paymentsPath(item.reference),
              'murabaha-agreement-row'
            )
          )
        : node('p', copy('No accepted agreements yet.'), 'secondary')
    );
  const heading = node('h2', copy('Agreement archive'), undefined, 'agreement-archive-heading');
  heading.id = 'agreement-archive-heading';
  const panel = detail(
    back,
    heading,
    node('p', copy('Reopen or print an accepted financing agreement.'), 'secondary')
  );
  if (agreements.length) {
    const list = node('ul', undefined, 'archive-list');
    for (const agreement of agreements) list.append(renderArchiveRow(agreement));
    panel.append(list);
  } else {
    panel.append(
      node('p', copy('No accepted agreements yet.'), 'state secondary', 'agreement-archive-empty')
    );
  }
  return panel;
}

function renderSettlementTotals({ offer, settlementSummary: summary }) {
  if (
    summary?.currency !== 'AED' ||
    summary.scheduledFils !== offer.totalFils ||
    !Number.isSafeInteger(summary.settledFils) ||
    !Number.isSafeInteger(summary.remainingFils) ||
    summary.remainingFils !== summary.scheduledFils - summary.settledFils ||
    summary.installments?.length !== offer.installments.length
  ) {
    throw new Error('Invalid installment totals');
  }
  const section = node('section', undefined, 'agreement-progress', 'settlement-summary');
  const totals = node('dl', undefined, 'transfer-terms');
  for (const [label, value] of [
    ['Scheduled total', summary.scheduledFils],
    ['Settled total', summary.settledFils],
    ['Remaining scheduled amount', summary.remainingFils],
  ]) {
    totals.append(node('dt', copy(label)), node('dd', money(value)));
  }
  section.append(node('h3', copy('Installment progress')), totals);
  return section;
}

function renderEarlySettlementEstimate({
  offerVersion,
  settlementSummary,
  earlySettlementEstimate: estimate,
}) {
  if (
    estimate?.currency !== settlementSummary.currency ||
    estimate.offerVersion !== offerVersion ||
    estimate.previouslySettledFils !== settlementSummary.settledFils ||
    estimate.outstandingFils !== settlementSummary.remainingFils
  ) {
    throw new Error('Invalid early-settlement estimate');
  }
  const section = node('section', undefined, 'agreement-progress', 'early-settlement-estimate');
  const totals = node('dl', undefined, 'transfer-terms');
  totals.append(
    node('dt', copy('Previously settled')),
    node('dd', money(estimate.previouslySettledFils)),
    node('dt', copy('Estimated outstanding amount')),
    node('dd', money(estimate.outstandingFils), undefined, 'early-settlement-outstanding')
  );
  section.append(
    node('h3', copy('Early-settlement estimate')),
    node(
      'p',
      copy(
        'Based on accepted offer version {version} and the settlement records itemized in the schedule below.',
        { version: offerVersion }
      ),
      'secondary'
    ),
    totals
  );
  if (estimate.outstandingFils === 0)
    section.append(node('p', copy('All scheduled installments are settled.')));
  section.append(
    node(
      'p',
      copy('Read-only demo estimate. No payment is taken, and no fees or rebates are applied.'),
      'secondary'
    )
  );
  return section;
}

function renderAgreement(agreement, print, visit) {
  const path = agreementPath(agreement.reference);
  const nav = node('div', undefined, 'statement-actions agreement-controls');
  if (print) {
    const panel = detail(nav, renderAgreementPaper(agreement));
    nav.append(
      link(copy('Back to agreement'), visit?.detail || path, 'text-link', 'agreement-print-back'),
      agreementPrintButton()
    );
    panel.classList.add('agreement-document', 'agreement-print-view');
    return panel;
  }
  if (visit?.payments)
    nav.append(
      link(copy('Back to financing payments'), visit.payments, 'text-link back', 'agreement-back-payments')
    );
  if (visit?.back)
    nav.append(link(copy('Back to activity'), visit.back, 'text-link back', 'agreement-back-activity'));
  nav.append(
    link(
      copy(visit?.archive ? 'Back to agreement archive' : 'Agreement archive'),
      'agreements',
      'text-link',
      'agreement-list-link'
    ),
    link(
      copy('Application status'),
      equipmentDraftPath(agreement.draftReference),
      'text-link',
      'agreement-draft-status'
    ),
    link(copy('Printable agreement'), visit?.print || `${path}/print`, 'text-link', 'agreement-print-view'),
    link(
      copy('Financing help'),
      `${servicingPath(agreement.reference)}${visit?.archive ? '?via=archive' : visit?.payments ? '?via=agreement-payments' : ''}`,
      'text-link',
      'agreement-servicing'
    )
  );
  const panel = detail(
    nav,
    node('h2', copy('Murabaha agreement'), undefined, 'agreement-heading'),
    node('p', copy('Synthetic demo · Non-binding. No deposit account was charged.'), 'warning'),
    node(
      'p',
      copy('Agreement reference: {reference}', { reference: agreement.reference }),
      'transfer-reference',
      'agreement-reference'
    ),
    node(
      'p',
      copy('Active · Accepted {date} UAE time (UTC+04:00)', {
        date: liveFormat(() => dubaiTimestamp(agreement.acceptedAt)),
      })
    ),
    renderSettlementTotals(agreement),
    renderEarlySettlementEstimate(agreement),
    renderOfferTerms(agreement.offer, agreement.settlementSummary.installments)
  );
  panel.classList.add('agreement-document');
  return panel;
}
