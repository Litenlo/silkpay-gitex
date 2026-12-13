const comparisonFields = [
  ['Bank acquisition cost', 'costFils'],
  ['Fixed markup', 'profitFils'],
  ['Additional fees', 'feeFils'],
  ['Upfront payment', 'upfrontFils'],
  ['Total sale price', 'totalFils'],
  ['Instalment amounts', 'installmentsFils'],
];
const pendingPlanSaves = new Map();

function planCount(count) {
  return liveFormat(() => currentFormats().numeric.format(count));
}

function planTerm(plan) {
  return copy(plan.installmentCount === 1 ? '{count} instalment' : '{count} instalments', {
    count: planCount(plan.installmentCount),
  });
}

function planField(plan, key) {
  if (key !== 'installmentsFils') return node('span', money(plan[key]), 'plan-money');
  const groups = [];
  plan.installmentsFils.forEach((amount, index) => {
    const previous = groups.at(-1);
    if (previous?.amount === amount) previous.end = index + 1;
    else groups.push({ amount, start: index + 1, end: index + 1 });
  });
  const schedule = node('ul', undefined, 'plan-schedule');
  for (const { amount, start, end } of groups) {
    const values = { start: planCount(start), end: planCount(end), amount: money(amount) };
    schedule.append(
      node(
        'li',
        copy(
          start === end ? 'Instalment {start}: {amount}' : 'Instalments {start}–{end}: {amount} each',
          values
        )
      )
    );
  }
  return schedule;
}

function comparisonTerms(plans) {
  const table = node('table', undefined, 'plan-matrix', 'equipment-plan-matrix');
  const caption = node('caption', copy('Estimate terms'));
  caption.className = 'plan-matrix-caption';
  const head = node('thead');
  const headings = node('tr');
  const term = node('th', copy('Estimate terms'));
  term.scope = 'col';
  headings.append(term);
  for (const plan of plans) {
    const heading = node('th', planTerm(plan));
    heading.scope = 'col';
    heading.dataset.plan = plan.planId;
    headings.append(heading);
  }
  head.append(headings);
  const body = node('tbody');
  for (const [label, key] of comparisonFields) {
    const row = node('tr', undefined, key === 'totalFils' ? 'plan-total' : undefined);
    const name = node('th', copy(label));
    name.scope = 'row';
    row.append(name);
    for (const plan of plans) {
      const cell = node('td');
      cell.dataset.plan = plan.planId;
      cell.append(planField(plan, key));
      row.append(cell);
    }
    body.append(row);
  }
  table.append(caption, head, body);
  const cards = node('div', undefined, 'plan-cards');
  for (const plan of plans) {
    const card = node('section', undefined, 'plan-card', 'equipment-plan-card');
    card.dataset.plan = plan.planId;
    const fields = node('dl');
    for (const [label, key] of comparisonFields) {
      const value = node('dd', undefined, key === 'totalFils' ? 'plan-total' : undefined);
      value.append(planField(plan, key));
      fields.append(node('dt', copy(label)), value);
    }
    const title = node('h3', planTerm(plan));
    title.id = `plan-card-title-${cards.children.length}`;
    card.setAttribute('aria-labelledby', title.id);
    card.append(title, fields);
    cards.append(card);
  }
  const terms = node('div', undefined, plans.length === 1 ? 'plan-terms plan-single' : 'plan-terms');
  terms.append(table, cards);
  return terms;
}

function planPendingKey(itemId) {
  return `silkpay.plan-save:${user.id}:${itemId}`;
}

function getPendingPlan(key) {
  if (pendingPlanSaves.has(key)) return pendingPlanSaves.get(key);
  try {
    const pending = JSON.parse(sessionStorage.getItem(key));
    return typeof pending?.saveKey === 'string' ? pending : null;
  } catch {
    return null;
  }
}

function setPendingPlan(key, value) {
  if (value) pendingPlanSaves.set(key, value);
  else pendingPlanSaves.delete(key);
  try {
    if (value) sessionStorage.setItem(key, JSON.stringify(value));
    else sessionStorage.removeItem(key);
  } catch {
    /* The in-memory state still guards this tab. */
  }
}

function loadEquipmentPlans(item, changed = false) {
  const area = 'available plans';
  const back = () => link(copy('Back to catalogue'), 'equipment', 'text-link back', 'equipment-plan-back');
  return loadPage(
    (signal) => request(`/api/equipment/${item}/plans`, { signal }),
    (data) => renderEquipmentPlans(data, changed, back),
    area,
    changed ? '[data-testid="equipment-plan-notice"]' : '[data-testid="equipment-plan-heading"]',
    (error) => {
      const heading = node(
        'h2',
        copy(error.status === 404 ? 'Equipment unavailable' : 'Plans couldn’t be loaded. Try again.'),
        undefined,
        'equipment-plan-heading'
      );
      const panel = detail(back(), heading);
      if (error.status !== 404)
        panel.append(
          button(copy('Try again'), () => loadEquipmentPlans(item, changed), 'equipment-plan-retry')
        );
      return panel;
    }
  );
}

function renderEquipmentPlans({ itemId, itemName, plans }, changed, back) {
  const heading = plans.length > 1 ? 'Compare financing plans' : 'Financing estimate';
  const panel = detail(
    back(),
    node('h2', copy(heading), undefined, 'equipment-plan-heading'),
    node('p', copy('Demo estimates · Not a firm offer'), 'warning plan-disclosure'),
    node('h3', demoLabel(itemId, itemName), 'financing-asset', 'equipment-plan-item')
  );
  panel.classList.add('equipment-plan-panel');
  const notice = node('p', undefined, 'secondary', 'equipment-plan-notice');
  notice.setAttribute('role', 'status');
  notice.hidden = !changed && plans.length > 1;
  if (!notice.hidden)
    setDisplay(
      notice,
      copy(
        changed
          ? 'Terms have changed. Review the refreshed plans before saving.'
          : plans.length
            ? 'One plan is available for this item.'
            : 'No financing plans are available for this item.'
      )
    );
  panel.append(notice);
  const terms = comparisonTerms(plans);
  if (plans.length) panel.append(terms);
  const choices = node('fieldset', undefined, 'plan-choices', 'equipment-plan-choices');
  choices.append(node('legend', copy('Choose a financing plan')));
  let selected;
  const key = planPendingKey(itemId);
  let pending = getPendingPlan(key);
  if (!plans.length && !pending) return panel;
  const save = button(
    copy('Save draft'),
    async () => {
      if (save.disabled || (!selected && !pending)) return;
      const body = pending ?? {
        itemId,
        planId: selected.planId,
        termsRevision: selected.termsRevision,
        saveKey: Array.from(crypto.getRandomValues(new Uint8Array(16)), (value) =>
          value.toString(16).padStart(2, '0')
        ).join(''),
      };
      setPendingPlan(key, body);
      pending = body;
      setDisplay(status, copy('Saving draft…'));
      choices.disabled = save.disabled = check.disabled = true;
      const signal = currentRead.signal;
      try {
        const draft = await financingPost('/api/murabaha/drafts', signal, body);
        if (!draft.reference) throw new Error('Missing draft reference');
        setPendingPlan(key, null);
        if (panel.isConnected && !signal.aborted) openSavedPlan(draft);
      } catch (error) {
        if (error.code === 'equipment_plan_changed' || error.status === 404) {
          setPendingPlan(key, null);
          if (panel.isConnected && !signal.aborted) loadEquipmentPlans(encodeURIComponent(itemId), true);
        } else if (panel.isConnected && !signal.aborted) {
          if (error.status === 401) return showSignIn('Your session ended. Sign in again.', true);
          showUncertain();
          check.focus();
        }
      }
    },
    'equipment-plan-save'
  );
  save.className = 'primary';
  save.disabled = true;
  const status = node(
    'p',
    copy('Comparing does not save a draft or submit an application.'),
    'secondary',
    'equipment-plan-status'
  );
  status.setAttribute('role', 'status');
  const check = button(
    copy('Check saved drafts'),
    async () => {
      if (!pending || check.disabled) return;
      check.disabled = true;
      const signal = currentRead.signal;
      try {
        const { drafts } = await request('/api/murabaha/drafts', { signal });
        if (!panel.isConnected || signal.aborted) return;
        const matching = drafts.find(
          (draft) => draft.saveKey === pending.saveKey && draft.item.id === itemId
        );
        if (matching) {
          setPendingPlan(key, null);
          return openSavedPlan(matching);
        }
        const reviewed = plans.find(
          (plan) => plan.planId === pending.planId && plan.termsRevision === pending.termsRevision
        );
        if (!reviewed) {
          // The original key can recover a late save or get a definitive conflict.
          // Never attach a different plan or revision to that key.
          save.hidden = save.disabled = false;
          setDisplay(save, copy('Retry the same save'));
          setDisplay(status, copy('No matching draft was found. You can retry the same save.'));
          save.focus();
          return;
        }
        const radio = [...choices.querySelectorAll('input')].find((input) => input.value === reviewed.planId);
        radio.checked = true;
        select(reviewed);
        setDisplay(status, copy('No matching draft was found. You can retry the same save.'));
        save.focus();
      } catch (error) {
        if (!panel.isConnected || signal.aborted) return;
        if (error.status === 401) return showSignIn('Your session ended. Sign in again.', true);
        showUncertain();
      } finally {
        check.disabled = false;
      }
    },
    'equipment-plan-check-save'
  );
  check.hidden = true;
  const actions = node('div', undefined, 'plan-actions');
  actions.append(status, check, save);

  function select(plan) {
    selected = plan;
    for (const element of terms.querySelectorAll('[data-plan]'))
      element.classList.toggle('plan-selected', element.dataset.plan === plan.planId);
    setDisplay(save, copy('Save draft · {term}', { term: planTerm(plan) }));
    save.disabled = false;
  }
  function showUncertain() {
    choices.disabled = save.disabled = true;
    check.hidden = check.disabled = false;
    setDisplay(status, copy('We couldn’t confirm the save. Check your drafts before trying again.'));
  }
  plans.forEach((plan, index) => {
    const input = node('input', undefined, undefined, `equipment-plan-select-${plan.planId}`);
    input.type = 'radio';
    input.name = 'equipment-plan';
    input.value = plan.planId;
    input.dataset.planId = plan.planId;
    input.id = `equipment-plan-${index}`;
    input.addEventListener('change', () => {
      if (input.checked) select(plan);
    });
    const option = node('label', undefined, 'plan-choice');
    option.htmlFor = input.id;
    option.append(input, node('span', planTerm(plan)));
    choices.append(option);
  });
  if (plans.length) panel.append(choices);
  else save.hidden = true;
  panel.append(actions);
  if (pending) showUncertain();
  return panel;
}

function openSavedPlan(draft) {
  location.hash = `#${equipmentDraftPath(draft.reference)}`;
}
