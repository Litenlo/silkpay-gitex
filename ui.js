const bankBase = document.documentElement.dataset.base || '';
const bankRoute = location.pathname.slice(bankBase.length);
const sandboxPath = ['/bank/', '/tour/'].includes(bankRoute) ? bankRoute.slice(0, -1) : '';
const browserRuntime = document.documentElement.dataset.runtime === 'browser';
const byId = (id) => document.getElementById(id);
const view = byId('customer-view');
const form = byId('credentials');
const signIn = byId('sign-in-button');
const signOut = byId('sign-out');
const errorAlert = byId('sign-in-error');
const message = byId('app-message');
const retry = byId('retry');
let currentRead;
let user;

function node(tag, text, className, testId) {
  const el = document.createElement(tag);
  if (text !== undefined) setDisplay(el, text);
  if (className) el.className = className;
  if (testId) el.dataset.testid = testId;
  return el;
}

function button(label, action, testId) {
  const el = node('button', label, undefined, testId);
  el.type = 'button';
  el.addEventListener('click', action);
  return el;
}

function link(label, route, className = 'text-link', testId) {
  const el = node('a', label, className, testId);
  el.href = `#${route}`;
  if (el.classList.contains('back')) withSilkIcon(el, 'back');
  return el;
}

async function request(path, { signal, reviver, ...options } = {}) {
  const timeout = AbortSignal.timeout(browserRuntime ? 45000 : 10000);
  const settings = {
    cache: 'no-store',
    ...options,
    signal: signal ? AbortSignal.any([signal, timeout]) : timeout,
  };
  const response = browserRuntime
    ? await window.browserBank(path, settings)
    : await fetch(sandboxPath + path, settings);
  if (!response.ok) {
    const payload = await response.json().catch(() => ({}));
    const message =
      typeof payload?.error === 'string'
        ? payload.error
        : 'The local service could not complete the request.';
    throw Object.assign(new Error(message), { status: response.status, code: payload?.code });
  }
  if (response.status === 204) return undefined;
  return reviver ? JSON.parse(await response.text(), reviver) : response.json();
}

function notice(text = '', action) {
  setDisplay(message, text ? copy(text) : text);
  retry.hidden = !action;
  retry.onclick = action || null;
}

function clearDashboard() {
  currentRead?.abort();
  currentRead = undefined;
  user = undefined;
  resetNotifications();
  paymentsReturn = undefined;
  estimateReturn = undefined;
  archiveReturn = undefined;
  selectedCustomerMonth = undefined;
  view.replaceChildren();
  view.removeAttribute('aria-busy');
  byId('dashboard').hidden = true;
  byId('session-controls').hidden = true;
  signOut.removeAttribute('title');
}

function showSignIn(text = '', focus = false) {
  clearDashboard();
  notice(text);
  byId('sign-in').hidden = false;
  byId('password').value = '';
  if (sandboxPath === '/bank') {
    byId('email').value = 'amina@example.test';
    byId('password').value = 'demo-only';
  }
  errorAlert.hidden = true;
  if (focus) byId('email').focus();
}

function showDashboard(profile, newSession = false) {
  user = profile;
  form.reset();
  notice();
  byId('sign-in').hidden = true;
  byId('dashboard').hidden = false;
  byId('session-controls').hidden = false;
  setDisplay(signOut, copy('{name} · Sign out', { name: profile.name }), 'title');
  if (newSession) history.replaceState(null, '', '#home');
  routePage(newSession);
  refreshNotificationBadge();
}

function focusContent(selector = 'h1, h2, [role="alert"]') {
  const target = view.querySelector(selector);
  if (!target) return;
  if (target.tabIndex < 0) target.tabIndex = -1;
  target.focus({ preventScroll: true });
  target.scrollIntoView({ block: 'nearest' });
}

// Keep an untranslated internal area out of the localized message.
function readStatusCopy(area, loading = false) {
  return liveFormat(() => {
    const label = silkPayLanguage === 'en' ? area : silkPayTranslations.get(area)?.[silkPayLanguage];
    if (!label) return translate(loading ? 'Loading…' : 'Couldn’t load this information.');
    return translate(loading ? 'Loading {area}…' : 'Couldn’t load {area}.', { area: label });
  });
}

function unavailable(area, action) {
  const panel = node('div', undefined, 'state', 'view-unavailable');
  const error = node('p', readStatusCopy(area));
  error.setAttribute('role', 'alert');
  withSilkIcon(error, 'error');
  panel.append(error, button(copy('Retry'), action, 'view-retry'));
  return panel;
}

async function loadPage(read, render, area, focus, renderError, loadingCopy) {
  currentRead?.abort();
  const controller = new AbortController();
  currentRead = controller;
  const loading = node(
    'p',
    loadingCopy ?? readStatusCopy(area, true),
    'state view-loading secondary',
    'view-loading'
  );
  loading.setAttribute('role', 'status');
  view.replaceChildren(loading);
  view.setAttribute('aria-busy', 'true');
  let rendered = false;
  try {
    const data = await read(controller.signal);
    if (currentRead !== controller) return;
    view.replaceChildren(render(data));
    rendered = true;
  } catch (error) {
    if (currentRead !== controller) return;
    if (error.status === 401) {
      showSignIn('Your session ended. Sign in again.', true);
      return;
    }
    if (renderError) {
      view.replaceChildren(renderError(error));
    } else if (error.status === 404) {
      view.replaceChildren(
        detail(
          node('h2', copy(area === 'equipment' ? 'Equipment unavailable' : 'Record not found')),
          link(copy('Back to Home'), 'home')
        )
      );
    } else {
      view.replaceChildren(unavailable(area, () => routePage(true)));
    }
  } finally {
    if (currentRead === controller) {
      view.removeAttribute('aria-busy');
      if (rendered && typeof focus === 'function') focus();
      else if (focus) focusContent(rendered && typeof focus === 'string' ? focus : undefined);
    }
  }
}

function focusReturnedRow(reference, fallback) {
  const row = Array.from(view.querySelectorAll('[data-reference]')).find(
    (item) => item.dataset.reference === reference
  );
  if (!row) return focusContent(fallback);
  row.focus({ preventScroll: true });
  row.scrollIntoView({ block: 'nearest' });
}

function routePage(focus = false, previousHash = '') {
  if (!user || signOut.disabled) return;
  const [path, query] = location.hash.slice(1).split('?');
  const route = path.split('/');
  const previous = previousHash.slice(1).split('?')[0].split('/');
  const previousReference = (index) => {
    try {
      return decodeURIComponent(previous[index] || '');
    } catch {
      return '';
    }
  };
  const params = new URLSearchParams(query);
  const read = (path, render, area, target = focus) =>
    loadPage((signal) => request(path, { signal }), render, area, target);
  const tabs = ['home', 'accounts', 'activity', 'transfers', 'recipients', 'notifications'];
  for (const tab of tabs) {
    const el = byId(`${tab}-tab`);
    if (tab === (tabs.includes(route[0]) ? route[0] : 'home')) el.setAttribute('aria-current', 'page');
    else el.removeAttribute('aria-current');
  }
  // Re-encode fragment segments before using them in API paths.
  const segment = (index) => {
    try {
      return encodeURIComponent(decodeURIComponent(route[index] || ''));
    } catch {
      return '';
    }
  };
  const id = segment(1);
  if (route[0] === 'notifications') {
    if (id && route.length === 2) {
      if (notificationVisit?.reference !== id) notificationVisit = undefined;
      return loadNotificationReceipt(id);
    }
    return loadNotificationInbox(focus);
  }
  notificationVisit = undefined;
  if (path === 'insights')
    return loadPage(readCustomerInsights, renderCustomerInsights, 'monthly insights', focus);
  if (route[0] === 'accounts') {
    const account = `accounts/${id}`;
    if (id && route.length === 3 && route[2] === 'insights') {
      const query = new URLSearchParams();
      for (const month of params.getAll('month')) query.append('month', month);
      return loadPage(
        (signal) =>
          request(`/api/${account}/insights${query.size ? `?${query}` : ''}`, {
            signal,
            reviver: parseInsightMoney,
          }),
        (data) => renderMonthlyInsights(data, account, params),
        'monthly insights',
        focus && query.size ? '#monthly-totals' : focus
      );
    }
    if (id && route[2] === 'activity' && segment(3) && route.length === 4) {
      const filters = new URLSearchParams(params.get('filters') || '');
      const back = account + (filters.size ? `?${filters}` : '');
      const reference = decodeURIComponent(segment(3));
      // Resolve the movement within this authenticated account and statement.
      return loadPage(
        async (signal) => {
          const statement = await request(`/api/${back}`, { signal });
          const entry = statement.activity.find((movement) => movement.reference === reference);
          if (!entry) throw Object.assign(new Error('Posted movement not found'), { status: 404 });
          return { entry, receipt: await readTransferReceipt(entry, signal) };
        },
        ({ entry, receipt }) => (receipt ? renderTransferReceipt(receipt, back) : renderEvent(entry, back)),
        'account movement',
        focus
      );
    }
    if (id && route.length === 2) {
      const filterQuery = params.size ? `?${params}` : '';
      const returning = previous[0] === 'accounts' && previous[1] === route[1] && previous[2] === 'activity';
      const target = returning
        ? () => focusReturnedRow(previousReference(3), '#statement-results')
        : focus && params.size
          ? '#statement-results'
          : focus;
      return read(
        `/api/${account}${filterQuery}`,
        (entry) => renderAccount(entry, id, params),
        'account',
        target
      );
    }
    return read('/api/accounts', renderAccounts, 'accounts');
  }
  if (route[0] === 'transfers') {
    if (id && route.length === 2)
      return read(`/api/transfers/${id}`, (receipt) => renderTransferReceipt(receipt), 'transfer receipt');
    return loadPage(
      (signal) =>
        Promise.all([
          request('/api/accounts', { signal }),
          request('/api/transfers/destinations', { signal }),
        ]),
      ([data, recipients]) => renderTransferForm(data.accounts, recipients),
      'transfer accounts'
    );
  }
  if (route[0] === 'recipients') return read('/api/recipients', renderRecipients, 'saved recipients');
  if (route[0] === 'activity') {
    const query = (params.get('q') || '').trim().slice(0, 120);
    const back = query ? `activity?${new URLSearchParams({ q: query })}` : 'activity';
    if (id && (route.length === 2 || (route.length === 3 && route[2] === 'print'))) {
      const suffix = query ? `?${new URLSearchParams({ q: query })}` : '';
      const visit = { back, detail: `activity/${id}${suffix}`, print: `activity/${id}/print${suffix}` };
      return loadPage(
        async (signal) => {
          const entry = await request(`/api/activity/${id}`, { signal });
          if (entry.agreementReference)
            return {
              agreement: await request(`/api/murabaha/${agreementPath(entry.agreementReference)}`, {
                signal,
              }),
            };
          if (route[2] === 'print') throw Object.assign(new Error('Agreement unavailable'), { status: 404 });
          return { entry, receipt: await readTransferReceipt(entry, signal) };
        },
        ({ entry, receipt, agreement }) =>
          agreement
            ? renderAgreement(agreement, route[2] === 'print', visit)
            : receipt
              ? renderTransferReceipt(receipt, back)
              : renderEvent(entry, back),
        route[2] === 'print' ? 'printable agreement' : 'activity record',
        focus,
        route[2] === 'print' ? (error) => renderAgreementLoadError(error, back) : undefined
      );
    }
    const target =
      previous[0] === 'activity' && previous[1]
        ? () => focusReturnedRow(previousReference(1), '#activity-results')
        : focus && query
          ? '#activity-results'
          : focus;
    return read('/api/activity', (data) => renderActivity(data, query), 'activity', target);
  }
  if (route[0] === 'agreements') {
    if (id) {
      const via = params.get('via');
      const fromArchive = via === 'archive';
      const fromPayments = via === 'payments';
      const suffix = fromArchive || fromPayments ? `?via=${via}` : '';
      if (route[2] === 'servicing') {
        const reference = decodeURIComponent(id);
        const back =
          via === 'payments'
            ? paymentsPath(reference)
            : `agreements/${id}${via === 'agreement-payments' ? '?via=payments' : suffix}`;
        const entry = { path, back, via, selected: params.get('request') };
        return loadPage(
          (signal) => request(servicingEndpoint(reference), { signal }),
          (data) => renderServicingRequests(reference, data, entry),
          'Financing help',
          entry.selected ? focusServicingRequest : focus,
          (error) => renderServicingLoadError(error, entry),
          copy('Loading request history…')
        );
      }
      const printing = route[2] === 'print';
      const visit = {
        archive: fromArchive,
        payments: fromPayments ? paymentsPath(decodeURIComponent(id)) : undefined,
        detail: `agreements/${id}${suffix}`,
        print: `agreements/${id}/print${suffix}`,
      };
      return loadPage(
        (signal) => request(`/api/murabaha/agreements/${id}`, { signal }),
        (agreement) => renderAgreement(agreement, printing, visit),
        printing ? 'printable agreement' : 'agreement',
        !printing && previous[0] === 'agreements' && previous[1] === id && previous[2] === 'servicing'
          ? '[data-testid="agreement-servicing"]'
          : focus,
        (error) => renderAgreementLoadError(error, printing ? visit.detail : visit.payments || 'agreements')
      );
    }
    const choosePayments = params.get('view') === 'payments';
    const returning = choosePayments ? false : Boolean(previous[0] === 'agreements' ? previous[1] : false);
    const target = returning ? () => restoreArchiveRow(previousReference(1)) : focus;
    return read(
      '/api/murabaha/agreements',
      (data) => renderAgreements(data, choosePayments),
      'agreements',
      target
    );
  }
  if (route[0] === 'equipment') {
    if (route[1] === 'compare' && segment(2)) return loadEquipmentPlans(segment(2));
    if (route[1] === 'payments') {
      const reference = segment(2);
      const decoded = reference ? decodeURIComponent(reference) : '';
      if (route.length === 4 && route[3] === 'estimate') return loadPaymentEstimate(decoded, true);
      const fromEstimate =
        previous[0] === 'equipment' &&
        previous[1] === 'payments' &&
        previous[3] === 'estimate' &&
        (previousReference(2) === decoded || !decoded);
      const returning = previous[0] === 'agreements' && (previous[1] === reference || !reference);
      const fromServicing = returning && previous[2] === 'servicing';
      return loadPayments(
        decoded,
        focus,
        fromEstimate ? 'estimate' : fromServicing ? 'servicing' : returning ? 'agreement' : undefined
      );
    }
    if (route[1] === 'drafts') {
      const reference = segment(2);
      if (reference && route[3] === 'offer')
        return read(
          `/api/murabaha/drafts/${reference}/offer`,
          (result) => renderFirmOffer(result, reference),
          'firm offer'
        );
      if (reference)
        return loadPage(
          (signal) => readEquipmentDraft(reference, signal),
          renderEquipmentDraft,
          'equipment draft',
          focus ? '[data-testid="equipment-draft-detail"]' : false
        );
      return read('/api/murabaha/drafts', renderEquipmentDrafts, 'equipment drafts');
    }
    const returnItem = previous[1] === 'compare' ? previousReference(2) : '';
    const target = returnItem ? () => focusContent(`[data-compare-item="${CSS.escape(returnItem)}"]`) : focus;
    return read('/api/equipment', renderEquipmentCatalogue, 'equipment', target);
  }
  return loadPage(readHome, renderHome, 'Home', focus);
}

async function restoreSession() {
  notice('Checking your session…');
  try {
    showDashboard(await request('/api/session'));
  } catch (error) {
    if (error.status === 401) showSignIn();
    else notice('Couldn’t check your session.', restoreSession);
  }
}

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (signIn.disabled) return;
  signIn.disabled = true;
  setDisplay(signIn, copy('Signing in…'));
  errorAlert.hidden = true;
  try {
    showDashboard(
      await request('/api/sign-in', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: byId('email').value, password: byId('password').value }),
      }),
      true
    );
  } catch (error) {
    if (!sandboxPath) byId('password').value = '';
    setDisplay(
      errorAlert,
      copy(
        error.status === 401 ? 'Email or password is incorrect. Try again.' : 'Couldn’t sign in. Try again.'
      )
    );
    errorAlert.hidden = false;
    errorAlert.focus();
  } finally {
    setDisplay(signIn, copy('Sign in'));
    signIn.disabled = false;
  }
});

signOut.addEventListener('click', async () => {
  if (signOut.disabled) return;
  signOut.disabled = true;
  clearDashboard();
  notice('Signing out…');
  try {
    await request('/api/sign-out', { method: 'POST' });
    history.replaceState(null, '', location.pathname);
    showSignIn('Signed out.', true);
  } catch {
    notice('Couldn’t confirm sign-out.', () => signOut.click());
    retry.focus();
  } finally {
    signOut.disabled = false;
  }
});

window.addEventListener('hashchange', (event) => routePage(true, new URL(event.oldURL).hash));
restoreSession();
