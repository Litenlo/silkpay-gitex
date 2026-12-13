function agreementDate(value) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) throw new Error('Invalid agreement date');
  const date = new Date(`${value}T00:00:00Z`);
  if (date.toISOString().slice(0, 10) !== value) throw new Error('Invalid agreement date');
  return liveFormat(() => calendarDay(date));
}

function renderAgreementPaper({ reference, acceptedAt, offerVersion, status, offer }) {
  if (
    !reference ||
    status !== 'active' ||
    !offer?.assetName ||
    offer.currency !== 'AED' ||
    !Number.isSafeInteger(offerVersion) ||
    offerVersion < 1 ||
    offer.offerVersion !== offerVersion ||
    !offer.installments?.length
  ) {
    throw new Error('Incomplete accepted agreement');
  }
  const paper = node('article', undefined, 'agreement-paper', 'agreement-paper');
  const heading = node('header');
  heading.append(
    node('p', 'SilkPay Personal', 'paper-brand'),
    node('h2', copy('Financing agreement'), undefined, 'agreement-heading'),
    node('p', copy('Equipment murabaha / Accepted demo copy'))
  );
  const metadata = node('section');
  metadata.append(
    node('h3', demoLabel(offer.assetId, offer.assetName)),
    node(
      'p',
      copy('Agreement reference: {reference} · Version {version}', { reference, version: offerVersion }),
      'transfer-reference',
      'agreement-reference'
    ),
    node(
      'p',
      copy('Active · Accepted {date} UAE time (UTC+04:00)', {
        date: liveFormat(() => dubaiTimestamp(acceptedAt)),
      })
    ),
    node('p', copy('Agreement start date: {date}', { date: agreementDate(offer.startDate) }))
  );
  const costs = node('section');
  const terms = node('dl', undefined, 'paper-terms');
  for (const [label, amount] of [
    ['Bank acquisition cost', offer.costFils],
    ['Fixed profit', offer.markupFils],
    ['Additional fees', offer.permittedExpenseFils],
    ['Upfront payment', offer.upfrontFils],
    ['Total sale price', offer.totalFils],
  ]) {
    const pair = node('div');
    pair.append(node('dt', copy(label)), node('dd', money(amount)));
    terms.append(pair);
  }
  costs.append(node('h3', copy('01 · Cost breakdown')), terms);
  const schedule = node('section');
  const table = node('table', undefined, 'paper-schedule', 'offer-installments');
  const head = table.createTHead().insertRow();
  for (const label of ['Due date (UAE)', 'Amount']) {
    const cell = node('th', copy(label));
    cell.scope = 'col';
    head.append(cell);
  }
  const body = table.createTBody();
  for (const [index, item] of offer.installments.entries()) {
    if (item.sequence !== index + 1) throw new Error('Invalid stored installment sequence');
    const row = body.insertRow();
    const date = node('time', agreementDate(item.dueDate));
    date.dateTime = item.dueDate;
    row.insertCell().append(date);
    setDisplay(row.insertCell(), money(item.amountFils));
  }
  schedule.append(node('h3', copy('02 · Installment schedule')), table);
  const notice = node('footer');
  notice.append(
    node('strong', copy('Demo record / Not legally binding')),
    node(
      'p',
      copy(
        'This is a simulated cost-plus equipment sale, not a cash loan. Acceptance does not debit a deposit account or collect an installment.'
      )
    )
  );
  paper.append(heading, metadata, costs, schedule, notice);
  return paper;
}

function documentPrintButton(label, testId) {
  const control = button(
    copy(label),
    () => {
      // The dialog may block or return asynchronously, depending on the browser.
      window.addEventListener(
        'afterprint',
        () => {
          if (control.isConnected) control.focus({ preventScroll: true });
        },
        { once: true }
      );
      control.focus({ preventScroll: true });
      window.print();
    },
    testId
  );
  control.className = 'primary';
  return control;
}

function agreementPrintButton() {
  return documentPrintButton('Print agreement', 'print-agreement');
}

function renderAgreementLoadError(error, back = 'agreements') {
  const missing = error.status === 404;
  const message = node(
    'p',
    copy(missing ? 'Agreement unavailable.' : 'Could not prepare the agreement. Nothing was sent to print.'),
    undefined,
    'agreement-print-error'
  );
  message.setAttribute('role', 'alert');
  return detail(
    node('h2', copy('Agreement unavailable')),
    message,
    ...(missing
      ? []
      : [button(copy('Retry loading agreement'), () => routePage(true), 'agreement-print-retry')]),
    link(copy('Back'), back, 'text-link back')
  );
}
