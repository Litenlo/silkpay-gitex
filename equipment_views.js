async function financingAction(
  panel,
  control,
  feedback,
  pending,
  operation,
  onSuccess,
  recover,
  peers = [control]
) {
  const { signal } = currentRead;
  if (control.disabled) return;
  const label = languageBindings.get(control)?.get('textContent') ?? control.textContent;
  for (const peer of peers) peer.disabled = true;
  setDisplay(control, copy(pending));
  feedback.replaceChildren();
  try {
    const result = await operation(signal);
    if (panel.isConnected && !signal.aborted) onSuccess(result);
  } catch (error) {
    if (!panel.isConnected || signal.aborted) return;
    if (error.status === 401) return showSignIn('Your session ended. Sign in again.', true);
    // A write might have succeeded despite the response. Do not enable the old action.
    feedback.append(
      node(
        'p',
        error.status && error.status < 500
          ? serviceErrorCopy(error)
          : copy('Could not confirm the result. Check the saved state before trying again.')
      )
    );
    const recovery = recover();
    feedback.append(recovery);
    recovery.focus();
  } finally {
    setDisplay(control, label);
  }
}

function financingPost(endpoint, signal, body) {
  return request(endpoint, {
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

function financingFeedback() {
  const feedback = node('div', undefined, 'financing-feedback transfer-error');
  feedback.setAttribute('role', 'alert');
  return feedback;
}

function equipmentDraftPath(reference) {
  return `equipment/drafts/${encodeURIComponent(reference)}`;
}

function equipmentArt(item) {
  if (item.imagePath !== '/assets/work-laptop-kit.png') return null;
  const picture = node('picture', undefined, 'photo-slot equipment-art');
  const mobile = node('source');
  mobile.media = '(max-width: 59.999rem)';
  mobile.srcset = `${bankBase}/assets/catalogue-mobile-480.jpg 480w, ${bankBase}/assets/catalogue-mobile-768.jpg 768w`;
  mobile.sizes = '(max-width: 25rem) calc(100vw - 5rem), 80vw';
  mobile.setAttribute('width', '768');
  mobile.setAttribute('height', '576');
  const art = node('img', undefined, undefined, 'equipment-art');
  art.width = 1440;
  art.height = 1080;
  art.decoding = 'async';
  art.loading = 'lazy';
  art.addEventListener(
    'error',
    () => {
      art.hidden = true;
    },
    { once: true }
  );
  setDisplay(art, copy('Graphite laptop with power adapter and coiled cable on a wood desk.'), 'alt');
  art.sizes = '(min-width: 90rem) 41.25rem, 50vw';
  art.srcset = `${bankBase}/assets/catalogue-desktop-720.jpg 720w, ${bankBase}/assets/catalogue-desktop-1440.jpg 1440w`;
  art.src = `${bankBase}/assets/catalogue-desktop-720.jpg`;
  picture.append(mobile, art);
  return picture;
}

function renderEquipmentCatalogue({ items }) {
  const navigation = node('div', undefined, 'statement-actions');
  navigation.append(
    link(copy('Your saved drafts'), 'equipment/drafts', 'text-link', 'equipment-drafts'),
    link(copy('Agreement archive'), 'agreements', 'text-link', 'equipment-agreements'),
    link(copy('Financing payments'), 'equipment/payments', 'text-link', 'equipment-payments')
  );
  const panel = detail(
    link(copy('Back to Home'), 'home', 'text-link back'),
    sectionHeading('Equipment catalogue', 'equipment', 'equipment-heading'),
    node('p', copy('Explore bank-owned equipment and save a synthetic murabaha estimate.'), 'secondary'),
    navigation
  );
  panel.classList.add('equipment-catalogue');
  const feedback = financingFeedback();
  const controls = [];
  if (!items.length)
    panel.append(
      node('p', copy('No bank-owned equipment is available right now.'), 'secondary', 'equipment-empty')
    );
  for (const item of items) {
    const card = node('section', undefined, 'equipment-item');
    const content = node('div');
    const art = equipmentArt(item);
    if (art) card.append(art);
    const create = button(
      copy('Create draft estimate'),
      () =>
        financingAction(
          panel,
          create,
          feedback,
          'Saving draft…',
          (signal) => financingPost('/api/murabaha/drafts', signal, { itemId: item.id }),
          (draft) => {
            location.hash = `#${equipmentDraftPath(draft.reference)}`;
          },
          () => link(copy('Check saved drafts'), 'equipment/drafts', 'text-link', 'equipment-check-drafts'),
          controls
        ),
      'equipment-create-draft'
    );
    controls.push(create);
    create.className = 'primary';
    const compare = link(
      copy('Compare plans'),
      `equipment/compare/${encodeURIComponent(item.id)}`,
      'text-link',
      'equipment-compare-plans'
    );
    compare.dataset.compareItem = item.id;
    const actions = node('div', undefined, 'statement-actions');
    actions.append(compare, create);
    content.append(
      node('h3', demoLabel(item.id, item.name)),
      node('p', copy('Bank acquisition cost: {amount}', { amount: money(item.costFils) }), 'secondary'),
      actions
    );
    card.append(content);
    panel.append(card);
  }
  panel.append(feedback);
  return panel;
}

function renderEquipmentDrafts({ drafts }) {
  return detail(
    link(copy('Back to catalogue'), 'equipment', 'text-link back'),
    node('h2', copy('Your saved drafts')),
    drafts.length
      ? rows(drafts, (draft) =>
          linkedRow(
            copy('{label} · {reference}', {
              label: demoLabel(draft.item.id, draft.item.name),
              reference: draft.reference,
            }),
            copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(draft.createdAt)) }),
            equipmentDraftPath(draft.reference),
            'equipment-draft-row'
          )
        )
      : node('p', copy('No equipment drafts yet.'), 'secondary', 'equipment-drafts-empty')
  );
}

async function readEquipmentDraft(reference, signal) {
  const endpoint = `/api/murabaha/drafts/${reference}`;
  const draft = await request(endpoint, { signal });
  // Possession is necessary, but the offer endpoint decides what can happen next.
  const review =
    draft.status === 'possession_recorded' ? await request(`${endpoint}/offer`, { signal }) : null;
  return { draft, review };
}

const murabahaEventLabels = {
  created: 'Customer · Draft created',
  submitted: 'Customer · Application submitted',
  verified: 'Simulated bank · Application verified',
  supplier_purchased: 'Simulated bank · Supplier purchase recorded',
  possession_recorded: 'Simulated bank · Possession recorded',
};

const murabahaProgress = {
  draft: 'Draft estimate saved. Submit the application when you are ready.',
  submitted: 'Application submitted. Waiting for simulated bank verification.',
  verified: 'Verification recorded. Waiting for the simulated supplier purchase.',
  supplier_purchased: 'Supplier purchase recorded. Waiting for simulated bank possession.',
  possession_recorded: 'Simulated bank possession recorded.',
};

const murabahaBankSteps = {
  submitted: ['verified', 'Simulate bank verification'],
  verified: ['supplier_purchased', 'Simulate supplier purchase'],
  supplier_purchased: ['possession_recorded', 'Simulate bank possession'],
};

function renderEquipmentDraft({ draft, review }) {
  const estimate = node('dl', undefined, 'transfer-terms');
  for (const [label, value] of [
    ['Bank acquisition cost', draft.item.costFils],
    ['Fixed markup', draft.item.profitFils],
    ['Estimated sale price', draft.totalFils],
    ['Additional fees', draft.feeFils],
    ['Upfront payment', draft.upfrontFils],
  ])
    estimate.append(node('dt', copy(label)), node('dd', money(value)));
  const installments = node('ol');
  for (const amount of draft.installmentsFils) installments.append(node('li', money(amount)));
  const events = node('ol', undefined, 'financing-history', 'murabaha-history');
  for (const event of draft.events) {
    const row = node('li');
    const time = node(
      'time',
      copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(event.occurredAt)) })
    );
    time.dateTime = event.occurredAt;
    row.append(node('strong', copy(murabahaEventLabels[event.kind] || 'Application update')), time);
    events.append(row);
  }
  const panel = detail(
    link(copy('Back to saved drafts'), 'equipment/drafts', 'text-link back', 'equipment-back-drafts'),
    node(
      'h2',
      copy(draft.status === 'draft' ? 'Murabaha draft estimate' : 'Application status'),
      undefined,
      'equipment-draft-detail'
    ),
    node('h3', demoLabel(draft.item.id, draft.item.name)),
    node(
      'p',
      copy('Reference: {reference}', { reference: draft.reference }),
      'transfer-reference',
      'equipment-draft-reference'
    )
  );
  panel.classList.add('financing-draft');
  const amounts = [
    node('h3', copy('Saved estimate')),
    node(
      'p',
      copy('Synthetic estimate only. No agreement, financing approval or account charge.'),
      'secondary'
    ),
    estimate,
    node('h3', copy('Estimated monthly installments')),
    installments,
  ];
  if (draft.planId) {
    const plan = node('p', planTerm(draft.item), 'secondary', 'equipment-draft-plan');
    plan.dataset.planId = draft.planId;
    panel.append(plan);
  }
  if (draft.status === 'draft') panel.append(...amounts);
  panel.append(renderMurabahaWorkflow(panel, draft, review), node('h3', copy('Draft history')), events);
  if (draft.status !== 'draft' && review?.state !== 'accepted') panel.append(...amounts);
  return panel;
}

function renderMurabahaWorkflow(panel, draft, review) {
  const workflow = node('section', undefined, 'murabaha-workflow', 'murabaha-workflow');
  const title = node('h3', copy('Application progress'));
  title.id = 'murabaha-workflow-title';
  workflow.setAttribute('aria-labelledby', title.id);
  const status = node(
    'p',
    copy(murabahaProgress[draft.status] || 'Application status'),
    'secondary',
    'murabaha-status'
  );
  status.setAttribute('role', 'status');
  const feedback = financingFeedback();
  workflow.append(title, status);
  const path = equipmentDraftPath(draft.reference);
  const bankStep = murabahaBankSteps[draft.status];
  const isDraft = draft.status === 'draft';
  if (isDraft || bankStep) {
    const [action, label] = isDraft ? ['submitted', 'Submit application'] : bankStep;
    const group = node('section', undefined, isDraft ? 'financing-customer' : 'financing-simulator');
    group.append(node('h4', copy(isDraft ? 'Customer action' : 'Simulated bank actions')));
    if (bankStep)
      group.append(
        node('p', copy('Demo only. No real bank or supplier operation takes place.'), 'secondary')
      );
    const control = button(
      copy(label),
      () =>
        financingAction(
          panel,
          control,
          feedback,
          'Saving action…',
          (signal) =>
            financingPost(`/api/murabaha/drafts/${encodeURIComponent(draft.reference)}/actions`, signal, {
              action,
            }),
          () => routePage('#murabaha-workflow-title'),
          () =>
            button(
              copy('Check saved application status'),
              () => routePage('#murabaha-workflow-title'),
              'murabaha-check-status'
            )
        ),
      `murabaha-${action.replaceAll('_', '-')}`
    );
    if (isDraft) control.className = 'primary';
    group.append(control);
    workflow.append(group);
  } else if (review?.state === 'accepted') {
    setDisplay(status, copy('Agreement accepted · Active demo'));
    workflow.append(
      node(
        'p',
        copy('Agreement reference: {reference}', { reference: review.agreementReference }),
        'transfer-reference',
        'draft-agreement-reference'
      ),
      link(
        copy('Open agreement'),
        agreementPath(review.agreementReference),
        'text-link',
        'draft-open-agreement'
      )
    );
  } else if (review?.state === 'available') {
    workflow.append(
      link(
        copy('Review firm offer'),
        `${path}/offer`,
        'primary financing-action-link',
        'murabaha-review-offer'
      )
    );
  } else if (review) {
    workflow.append(
      node('p', copy(offerStatusCopy(review.state)), undefined, 'draft-offer-unavailable'),
      link(copy('Check firm offer status'), `${path}/offer`, 'text-link', 'draft-check-offer')
    );
  }
  workflow.append(feedback);
  return workflow;
}
