const servicingTopics = {
  statement: 'Financing statement',
  schedule: 'Payment schedule',
  agreement: 'Accepted agreement',
};
const servicingStates = { submitted: 'Submitted', replied: 'Replied' };
const servicingSelection = '[data-testid="servicing-selected"]';

function focusServicingRequest() {
  // The requested reference may no longer be available to the signed-in customer.
  focusContent(`${servicingSelection}, [data-testid="servicing-request-unavailable"]:not([hidden])`);
}

function servicingPath(reference) {
  return `${agreementPath(reference)}/servicing`;
}

function servicingEndpoint(reference) {
  return `/api/murabaha/${agreementPath(reference)}/servicing-requests`;
}

function servicingBack(entry) {
  return link(
    copy(entry.via === 'payments' ? 'Back to financing payments' : 'Back to agreement'),
    entry.back,
    'text-link back',
    'servicing-back'
  );
}

function servicingReference(reference) {
  const token = node('bdi', reference);
  token.dir = 'ltr';
  return token;
}

function servicingRequestPath(entry, reference) {
  const query = new URLSearchParams({ request: reference });
  if (['payments', 'agreement-payments', 'archive'].includes(entry.via)) query.set('via', entry.via);
  return `${entry.path}?${query}`;
}

function servicingHistoryRow(item, entry, selected) {
  const row = node('li', undefined, undefined, 'servicing-request');
  const title = node(
    'h4',
    copy(servicingTopics[item.topic]),
    undefined,
    selected ? 'servicing-selected' : undefined
  );
  const open = link(
    undefined,
    servicingRequestPath(entry, item.reference),
    'text-link',
    'servicing-open-request'
  );
  open.append(servicingReference(item.reference));
  if (selected) open.setAttribute('aria-current', 'true');
  row.append(title, open, node('p', copy('Version {version}', { version: item.offerVersion }), 'secondary'));
  const events = node('ol', undefined, 'servicing-events', 'servicing-events');
  for (const { status, at } of item.events) {
    const event = node('li');
    const time = node('time', copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(at)) }));
    time.dateTime = at;
    event.append(node('span', copy('{status}: ', { status: copy(servicingStates[status]) })), time);
    events.append(event);
  }
  row.append(
    events,
    node('p', copy('Synthetic reply'), 'secondary'),
    node('p', copy(item.reply), undefined, 'servicing-reply')
  );
  return row;
}

function renderServicingLoadError(error, entry) {
  const missing = error.status === 404;
  const heading = node('h2', copy('Financing help'));
  const message = node(
    'p',
    copy(missing ? 'This agreement is unavailable.' : 'Could not load request history.'),
    undefined,
    'servicing-load-error'
  );
  message.setAttribute('role', 'alert');
  const panel = detail(servicingBack(entry), heading, message);
  if (!missing) panel.append(button(copy('Retry'), () => routePage(true), 'servicing-load-retry'));
  return panel;
}

function renderServicingRequests(reference, { offerVersion, requests }, entry) {
  const metadata = node('p', undefined, 'servicing-reference');
  const token = servicingReference(reference);
  token.dataset.testid = 'servicing-agreement-reference';
  metadata.append(
    node('span', copy('Agreement reference: {reference}', { reference: '' })),
    token,
    node('span', copy('Version {version}', { version: offerVersion }), 'secondary')
  );
  const panel = detail(
    servicingBack(entry),
    node('h2', copy('Financing help'), undefined, 'servicing-heading'),
    metadata
  );
  panel.classList.add('servicing-page');
  const layout = node('div', undefined, 'servicing-layout');
  const formCard = node('section', undefined, 'servicing-card');
  formCard.append(
    node('h3', copy('New request')),
    node(
      'p',
      copy('Demo requests receive an immediate synthetic reply. Do not enter personal information.'),
      'secondary'
    )
  );
  const form = node('form', undefined, undefined, 'servicing-form');
  form.noValidate = true; // Keep validation text and focus in the active app locale.
  const label = node('label', copy('Help topic'));
  const topic = node('select', undefined, undefined, 'servicing-topic');
  topic.id = label.htmlFor = 'servicing-topic';
  topic.required = true;
  const placeholder = node('option', copy('Choose a topic'));
  placeholder.value = '';
  topic.append(placeholder);
  for (const [value, text] of Object.entries(servicingTopics)) {
    const option = node('option', copy(text));
    option.value = value;
    topic.append(option);
  }
  const inlineError = node(
    'p',
    copy('Choose a topic before sending.'),
    'servicing-error',
    'servicing-topic-error'
  );
  inlineError.id = 'servicing-topic-error';
  inlineError.setAttribute('role', 'alert');
  inlineError.hidden = true;
  const clearError = () => {
    inlineError.hidden = true;
    topic.removeAttribute('aria-invalid');
    topic.removeAttribute('aria-describedby');
  };
  topic.addEventListener('change', () => {
    if (Object.hasOwn(servicingTopics, topic.value)) clearError();
  });
  const send = node('button', copy('Send request'), 'primary', 'servicing-send');
  send.type = 'submit';
  const feedback = node('p', undefined, 'secondary servicing-feedback', 'servicing-feedback');
  feedback.setAttribute('role', 'status');
  form.append(label, topic, inlineError, send, feedback);
  formCard.append(form);

  const historyCard = node('section', undefined, 'servicing-card');
  const historyList = node('ul', undefined, 'archive-list');
  const empty = node('p', copy('No servicing requests yet.'), 'secondary', 'servicing-empty');
  const missing = node(
    'p',
    copy('This request is unavailable.'),
    'secondary',
    'servicing-request-unavailable'
  );
  missing.setAttribute('role', 'alert');
  historyCard.append(node('h3', copy('Request history')), missing, empty, historyList);
  layout.append(formCard, historyCard);
  panel.append(layout);

  let receipts = new Map(requests.map((item) => [item.reference, item]));
  let selected = entry.selected;
  const drawHistory = () => {
    empty.hidden = receipts.size > 0 || Boolean(selected);
    missing.hidden = !selected || receipts.has(selected);
    historyList.replaceChildren();
    for (const item of receipts.values())
      historyList.append(servicingHistoryRow(item, entry, item.reference === selected));
  };
  drawHistory();
  const page = currentRead;
  let pending;
  let busy = false;
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (busy) return;
    if (!pending && !Object.hasOwn(servicingTopics, topic.value)) {
      topic.setAttribute('aria-invalid', 'true');
      topic.setAttribute('aria-describedby', inlineError.id);
      inlineError.hidden = false;
      topic.focus();
      return;
    }
    clearError();
    pending ??= { offerVersion, topic: topic.value, submissionKey: crypto.randomUUID() };
    busy = true;
    topic.disabled = true;
    // Keep focus on the submit button while guarding duplicate writes in the handler.
    send.setAttribute('aria-disabled', 'true');
    setDisplay(feedback, copy('Sending request…'));
    const hash = location.hash;
    const active = () => panel.isConnected && currentRead === page && location.hash === hash;
    let saved = false;
    try {
      const item = await financingPost(servicingEndpoint(reference), page.signal, pending);
      if (!active()) return;
      receipts.delete(item.reference);
      receipts = new Map([[item.reference, item], ...receipts]);
      selected = item.reference;
      drawHistory();
      pending = undefined;
      topic.value = '';
      setDisplay(feedback, copy('Request saved. A synthetic reply is in your history.'));
      history.replaceState(null, '', `#${servicingRequestPath(entry, selected)}`);
      saved = true;
    } catch (error) {
      if (!active()) return;
      if (error.status === 401) return showSignIn('Your session ended. Sign in again.', true);
      if (error.status && error.status < 500) {
        pending = undefined;
        setDisplay(feedback, copy('Request could not be sent. Check the agreement and try again.'));
      } else {
        // A lost response may follow a successful write; Retry reuses the same key and topic.
        setDisplay(feedback, copy('Could not confirm the request. Retry the same submission.'));
      }
    } finally {
      busy = false;
      send.removeAttribute('aria-disabled');
      topic.disabled = Boolean(pending);
      setDisplay(send, copy(pending ? 'Retry' : 'Send request'));
      if (saved) focusServicingRequest();
      else if (active()) (pending ? send : topic).focus();
    }
  });
  return panel;
}
