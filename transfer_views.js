function transferPicker(label, name, accounts, selected) {
  const field = node('label', label);
  const select = node('select', undefined, 'transfer-control', `transfer-${name.toLowerCase()}`);
  select.name = name;
  for (const account of accounts) {
    const option = node(
      'option',
      account.balanceFils == null
        ? account.name
        : copy('{label} · {amount}', {
            label: demoLabel(account.id, account.name),
            amount: money(account.balanceFils),
          })
    );
    option.value = account.id;
    select.append(option);
  }
  select.value = selected;
  field.append(select);
  return field;
}

function transferMessage() {
  const message = node('p', copy(''), 'transfer-error', 'transfer-error');
  message.id = 'transfer-error';
  message.hidden = true;
  message.setAttribute('role', 'alert');
  return message;
}

// Keep visibility explicit so feedback does not depend on :empty style invalidation.
function setTransferMessage(output, text = '') {
  output.hidden = !text;
  setDisplay(output, typeof text === 'string' && text ? copy(text) : text);
}

async function transferAction(panel, output, controls, pendingText, operation, onSuccess, onFailure) {
  const signal = currentRead.signal;
  const trigger = controls[0];
  const label = languageBindings.get(trigger)?.get('textContent') ?? trigger.textContent;
  controls.forEach((control) => {
    control.disabled = true;
  });
  setDisplay(trigger, copy(pendingText));
  panel.setAttribute('aria-busy', 'true');
  setTransferMessage(output);
  let result;
  let failure;
  try {
    result = await operation(signal);
  } catch (error) {
    failure = error;
  } finally {
    setDisplay(trigger, label);
    panel.removeAttribute('aria-busy');
    controls.forEach((control) => {
      control.disabled = false;
    });
  }
  if (!panel.isConnected || signal.aborted) return;
  if (!failure) onSuccess(result);
  else if (failure.status === 401) showSignIn('Your session ended. Sign in again.', true);
  else onFailure(failure);
}

function transferRequest(path, { signal, body } = {}) {
  return request(path, {
    signal,
    method: 'POST',
    ...(body
      ? {
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
        }
      : {}),
  });
}

function normalizeTransferInput(raw, language) {
  if (language === 'ar') {
    const normalized = raw
      .replace(/[٠-٩۰-۹]/g, (digit) => String(digit.codePointAt(0) - (digit <= '٩' ? 0x660 : 0x6f0)))
      .replace(/٫/g, '.');
    if (!/^\d+(?:\.\d{1,2})?$/.test(normalized) || !/[1-9]/.test(normalized)) return null;
    return normalized;
  }
  if (language !== 'fr') return raw;
  if (!/^\d+(?:[.,]\d{1,2})?$/.test(raw) || !/[1-9]/.test(raw)) return null;
  return raw.replace(',', '.');
}

function renderTransferForm(accounts, recipients, draft = {}) {
  const heading = node('h2', copy(recipients.length ? 'Transfer money' : 'Transfer between your accounts'));
  if (!accounts.length || accounts.length + recipients.length < 2)
    return detail(heading, node('p', copy('No eligible destinations are available.')));
  const fields = node('form', undefined, 'transfer-form', 'transfer-form');
  const source = transferPicker(copy('From account'), 'sourceId', accounts, draft.sourceId || accounts[0].id);
  const destination = transferPicker(
    copy('To account'),
    'destinationId',
    [...accounts, ...recipients],
    draft.destinationId || (accounts[1] || recipients[0]).id
  );
  const destinationControl = destination.querySelector('select');
  const amount = node('input', undefined, 'transfer-control', 'transfer-amount');
  amount.name = 'amount';
  amount.dir = 'ltr';
  amount.inputMode = 'decimal';
  amount.autocomplete = 'off';
  amount.maxLength = 20;
  // Validate explicitly so the error follows the app language rather than browser chrome.
  amount.setAttribute('aria-required', 'true');
  amount.value = draft.amount || '';
  const amountLabel = node('label', copy('Amount (AED)'));
  amountLabel.append(amount);
  const hint = node(
    'p',
    copy('Enter an ungrouped amount, for example 125.50 AED.'),
    'secondary',
    'transfer-amount-hint'
  );
  hint.id = 'transfer-amount-hint';
  amount.setAttribute('aria-describedby', hint.id);
  const output = transferMessage();
  const review = node('button', copy('Review transfer'), 'primary', 'transfer-review');
  review.type = 'submit';
  const clearError = () => {
    setTransferMessage(output);
    for (const input of [amount, destinationControl]) {
      input.removeAttribute('aria-invalid');
      input.removeAttribute('aria-describedby');
    }
    amount.setAttribute('aria-describedby', hint.id);
  };
  const showError = (text, input) => {
    setTransferMessage(output, text);
    if (input !== review) {
      input.setAttribute('aria-invalid', 'true');
      input.setAttribute('aria-describedby', input === amount ? `${hint.id} ${output.id}` : output.id);
    }
    input.focus();
  };
  fields.append(source, destination, amountLabel, hint, output, review);
  fields.addEventListener('input', clearError);
  const panel = detail(
    heading,
    node(
      'p',
      copy(
        recipients.length
          ? 'Move simulated AED between your accounts or send it to an approved recipient.'
          : 'Move simulated AED between accounts you own.'
      ),
      'secondary'
    ),
    fields
  );
  panel.classList.add('transfer-entry');
  fields.addEventListener('submit', (event) => {
    event.preventDefault();
    if (review.disabled) return;
    clearError();
    const input = Object.fromEntries(new FormData(fields));
    if (input.sourceId === input.destinationId) {
      showError('Choose two different accounts.', destinationControl);
      return;
    }
    const canonicalAmount = normalizeTransferInput(input.amount, silkPayLanguage);
    if (canonicalAmount === null || !input.amount.trim()) {
      showError('Enter a positive AED amount with at most two decimal places within the demo limit.', amount);
      return;
    }
    transferAction(
      panel,
      output,
      [review, ...fields.querySelectorAll('select, input')],
      'Preparing review…',
      (signal) =>
        transferRequest('/api/transfers/quote', { signal, body: { ...input, amount: canonicalAmount } }),
      (quote) => {
        view.replaceChildren(renderTransferReview(quote, accounts, recipients, input));
        focusContent();
      },
      (error) =>
        showError(
          serviceErrorCopy(error),
          error.code === 'invalid_accounts'
            ? destinationControl
            : [400, 409].includes(error.status)
              ? amount
              : review
        )
    );
  });
  return panel;
}

function transferTerms(record) {
  const terms = node('dl', undefined, 'transfer-terms', 'transfer-terms');
  const party = (name, id) =>
    id ? copy('{label} · {reference}', { label: demoLabel(id, name), reference: id }) : name;
  const fields = [
    ['Debited from', party(record.sourceName, record.sourceId)],
    ['Credited to', party(record.destinationName, record.destinationId)],
  ];
  if (record.direction === 'credit') fields.push(['Amount credited', money(record.amountFils)]);
  else fields.push(['Fee', money(record.feeFils)], ['Total debit', money(record.totalDebitFils)]);
  for (const [label, value] of fields) terms.append(node('dt', copy(label)), node('dd', value));
  return terms;
}

function transferSummary(title, record, testId) {
  const summary = node('div', undefined, 'transfer-overview');
  summary.append(
    sectionHeading(title, testId === 'transfer-receipt' ? 'receipt' : 'transfers', testId),
    node('bdi', money(record.amountFils), 'amount', 'transfer-summary-amount')
  );
  return summary;
}

function renderTransferReview(quote, accounts, recipients, draft) {
  const output = transferMessage();
  const edit = button(
    copy('Edit transfer'),
    () => {
      view.replaceChildren(renderTransferForm(accounts, recipients, draft));
      view.querySelector('[data-testid="transfer-amount"]').focus();
    },
    'transfer-edit'
  );
  const cancel = button(
    copy('Cancel'),
    () => {
      view.replaceChildren(renderTransferForm(accounts, recipients));
      focusContent();
    },
    'transfer-cancel'
  );
  const confirm = button(
    copy('Confirm transfer'),
    () =>
      transferAction(
        layout,
        output,
        [confirm, edit, cancel],
        'Confirming transfer…',
        (signal) =>
          transferRequest(`/api/transfers/${encodeURIComponent(quote.reference)}/confirm`, { signal }),
        (receipt) => {
          location.hash = `#transfers/${encodeURIComponent(receipt.reference)}`;
          refreshNotificationBadge();
        },
        (error) => {
          const uncertain = !error.status || error.status >= 500;
          setTransferMessage(
            output,
            uncertain
              ? 'The result could not be confirmed. Retry this same quote to check whether it posted.'
              : serviceErrorCopy(error)
          );
          edit.hidden = cancel.hidden = uncertain;
          setDisplay(confirm, copy(uncertain ? 'Retry confirmation' : 'Confirm transfer'));
          confirm.focus();
        }
      ),
    'transfer-confirm'
  );
  confirm.className = 'primary';
  const actions = node('div', undefined, 'statement-actions');
  actions.append(confirm, edit, cancel);
  const layout = node('div', undefined, 'transfer-layout transfer-review');
  const summary = transferSummary('Review transfer', quote, 'transfer-review-heading');
  const total = node('p', undefined, 'transfer-total-callout');
  total.append(
    node('span', copy('Total debit'), 'secondary'),
    node('bdi', money(quote.totalDebitFils), undefined, 'transfer-review-total')
  );
  summary.append(total);
  layout.append(
    summary,
    detail(
      transferTerms(quote),
      node(
        'p',
        copy('Quote expires {date} UAE time. No money moves until you confirm.', {
          date: liveFormat(() => dubaiTimestamp(quote.expiresAt)),
        }),
        'secondary'
      ),
      output,
      actions
    )
  );
  return layout;
}

function renderTransferReceipt(receipt, back = 'activity') {
  const time = node(
    'time',
    copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(receipt.postedAt)) }),
    undefined,
    'transfer-posted-at'
  );
  time.dateTime = receipt.postedAt;
  const layout = node('div', undefined, 'transfer-layout');
  const summary = transferSummary('Transfer posted', receipt, 'transfer-receipt');
  summary.append(
    node(
      'p',
      copy(
        { internal: 'Between your own accounts', debit: 'Sent transfer', credit: 'Received transfer' }[
          receipt.direction
        ] || 'Posted movement'
      ),
      'secondary'
    )
  );
  const actions = node('div', undefined, 'statement-actions');
  const backLabel =
    back === 'notifications'
      ? 'Back to notifications'
      : back.startsWith('activity')
        ? 'View activity'
        : 'Back to statement';
  actions.append(
    link(copy(backLabel), back, 'text-link back', 'transfer-receipt-back'),
    link(copy('View accounts'), 'accounts', 'text-link', 'transfer-receipt-accounts'),
    documentPrintButton('Print receipt', 'print-transfer-receipt')
  );
  layout.append(
    summary,
    detail(
      node(
        'p',
        copy('Reference: {reference}', { reference: receipt.reference }),
        'transfer-reference',
        'transfer-reference'
      ),
      time,
      transferTerms(receipt),
      node('p', copy('Synthetic demo receipt'), 'secondary'),
      actions
    )
  );
  layout.classList.add('posted-receipt');
  return layout;
}

async function readTransferReceipt(entry, signal) {
  if (entry.kind !== 'transfer') return null;
  try {
    return await request(`/api/transfers/${encodeURIComponent(entry.reference)}`, { signal });
  } catch (error) {
    // Previously posted ledger entries might predate receipts.
    if (error.status === 404) return null;
    throw error;
  }
}
