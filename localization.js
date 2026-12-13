'use strict';

const localeSettings = Object.freeze({ en: 'en-AE', ar: 'ar-AE-u-ca-gregory-nu-arab', fr: 'fr-FR' });
const languageKey = 'silkpay.language';
const languageBindings = new WeakMap();
const localeFormatters = new Map();
const arabicPluralRules = new Intl.PluralRules('ar-AE');
const latinAEDGrouping = new Intl.NumberFormat('en-AE');
let silkPayLanguage = 'en';

function translate(english, values = {}) {
  const template = silkPayTranslations.get(english)?.[silkPayLanguage] ?? english;
  return template.replace(/\{(\w+)\}/g, (placeholder, name) =>
    Object.hasOwn(values, name) ? String(values[name]) : placeholder
  );
}

class LocalizedValue {
  constructor(render) {
    this.render = render;
  }
  toString() {
    return this.render();
  }
}

const bidiPlaceholders = new Map([
  ['reference', 'ltr'],
  ['id', 'ltr'],
  ['amount', 'auto'],
  ['name', 'auto'],
  ['label', 'auto'],
  ['source', 'auto'],
  ['destination', 'auto'],
]);
const localizedNodes = new WeakMap();

function copy(english, values = {}) {
  const value = new LocalizedValue(() => translate(english, values));
  if (Object.keys(values).some((key) => bidiPlaceholders.has(key))) {
    value.parts = () => {
      const template = silkPayTranslations.get(english)?.[silkPayLanguage] ?? english;
      return template.split(/(\{\w+\})/).map((text) => {
        const key = /^\{(\w+)\}$/.exec(text)?.[1];
        if (!key || !Object.hasOwn(values, key)) return document.createTextNode(text);
        const content = String(values[key]);
        if (!bidiPlaceholders.has(key)) return document.createTextNode(content);
        const token = document.createElement('bdi');
        token.dir = values[key]?.bidiDirection ?? bidiPlaceholders.get(key);
        token.textContent = content;
        return token;
      });
    };
  }
  return value;
}

function liveFormat(render) {
  return new LocalizedValue(render);
}

function setDisplay(element, value, attribute = 'textContent') {
  let bindings = languageBindings.get(element);
  if (value instanceof LocalizedValue) {
    if (!bindings) {
      bindings = new Map();
      languageBindings.set(element, bindings);
    }
    element.dataset.localeBound = '';
    bindings.set(attribute, value);
  } else {
    bindings?.delete(attribute);
    if (bindings?.size === 0) delete element.dataset.localeBound;
  }
  if (attribute !== 'textContent') element.setAttribute(attribute, value);
  else if (value instanceof LocalizedValue) {
    // Update only the generated label, preserving controls, badges and focus.
    if (element.tagName !== 'OPTION' && (value.parts || value.bidiDirection || localizedNodes.has(element))) {
      const existing =
        localizedNodes.get(element) ??
        (element.firstChild?.nodeType === Node.TEXT_NODE ? [element.firstChild] : []);
      const parts = value.parts?.() ?? [document.createTextNode(String(value))];
      if (value.bidiDirection && element.tagName !== 'BDI') {
        const token = document.createElement('bdi');
        token.dir = value.bidiDirection;
        token.append(...parts.splice(0));
        parts.push(token);
      }
      existing.forEach((child) => child.remove());
      element.prepend(...parts);
      localizedNodes.set(element, parts);
    } else {
      const first = element.firstChild;
      if (first?.nodeType === Node.TEXT_NODE) first.data = String(value);
      else element.prepend(document.createTextNode(String(value)));
    }
  } else {
    localizedNodes.delete(element);
    element.textContent = value;
  }
}

// Match both the stable ID and the original bank-authored label. Never
// translate a nickname, a recipient name, or a different asset by text alone.
const demoLabelKeys = new Map([
  ['SP-A-CUR', 'Everyday Current'],
  ['SP-B-CUR', 'Everyday Current'],
  ['SP-A-SAV', 'Savings'],
  ['SP-E-LAPTOP', 'Work Laptop Kit'],
]);

function demoLabel(id, original) {
  return demoLabelKeys.get(id) === original ? copy(original) : original;
}

function currentFormats() {
  if (!localeFormatters.has(silkPayLanguage)) {
    const locale = localeSettings[silkPayLanguage];
    const numeric = new Intl.NumberFormat(locale);
    localeFormatters.set(silkPayLanguage, {
      numeric,
      fraction: new Intl.NumberFormat(locale, { minimumIntegerDigits: 2, useGrouping: false }),
      decimal: numeric.formatToParts(1.1).find(({ type }) => type === 'decimal').value,
      timestamp: new Intl.DateTimeFormat(locale, {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: 'Asia/Dubai',
      }),
      month: new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric', timeZone: 'UTC' }),
      day: new Intl.DateTimeFormat(silkPayLanguage === 'en' ? 'en-GB' : locale, {
        dateStyle: 'medium',
        timeZone: 'UTC',
      }),
    });
  }
  return localeFormatters.get(silkPayLanguage);
}

function formatAED(fils) {
  if (typeof fils !== 'bigint' && !Number.isSafeInteger(fils)) throw new Error('Invalid AED amount');
  const exact = BigInt(fils);
  const absolute = exact < 0n ? -exact : exact;
  const { numeric, fraction, decimal } = currentFormats();
  const amount = `${exact < 0n ? '−' : ''}${numeric.format(absolute / 100n)}${decimal}${fraction.format(absolute % 100n)}`;
  if (silkPayLanguage === 'ar')
    return `${exact < 0n ? '−' : ''}AED ${latinAEDGrouping.format(absolute / 100n)}.${String(absolute % 100n).padStart(2, '0')}`;
  if (silkPayLanguage === 'fr') return `${amount}\u00a0AED`;
  return exact < 0n ? `−AED ${amount.slice(1)}` : `AED ${amount}`;
}

function money(fils) {
  if (!Number.isSafeInteger(fils) || fils < 0) throw new Error('Invalid AED amount');
  return aedValue(fils);
}

function aedValue(fils, prefix = () => '') {
  const value = liveFormat(() => `${prefix()}${formatAED(fils)}`);
  value.bidiDirection = 'ltr';
  return value;
}

function unreadCopy(count, navigation = false) {
  const variants = {
    zero: 'No unread notifications',
    one: 'One unread notification',
    two: 'Two unread notifications',
    few: '{count} unread notifications (few)',
    many: '{count} unread notifications (many)',
    other: '{count} unread notifications',
  };
  return liveFormat(() => {
    const values = { count: currentFormats().numeric.format(count) };
    if (silkPayLanguage === 'ar') {
      const state = translate(variants[arabicPluralRules.select(count)], values);
      return navigation ? translate('Notifications: {state}', { state }) : state;
    }
    if (silkPayLanguage === 'fr' && count === 1) {
      const state = translate('{count} unread notification', values);
      return navigation ? translate('Notifications: {state}', { state }) : state;
    }
    return translate(navigation ? 'Notifications, {count} unread' : '{count} unread', values);
  });
}

// A due date is a calendar date, not a Dubai instant. Preserve the canonical
// ISO display in English and the ISO value on the wire.
function dueDateCopy(value) {
  return liveFormat(() => (silkPayLanguage !== 'en' ? calendarDay(new Date(`${value}T00:00:00Z`)) : value));
}

function serviceErrorCopy(error) {
  if (error.code && Object.hasOwn(serviceErrorKeys, error.code)) return copy(serviceErrorKeys[error.code]);
  return liveFormat(() =>
    silkPayLanguage !== 'en'
      ? translate('The local service could not complete the request.')
      : error.status && error.status < 500
        ? error.message
        : 'The local service could not complete the request.'
  );
}

const serviceErrorKeys = Object.freeze({
  equipment_required: 'Choose an equipment item.',
  equipment_unavailable: 'Equipment is unavailable.',
  estimate_unavailable: 'An estimate is unavailable for this item.',
  invalid_application_action: 'Choose a valid application action.',
  draft_missing: 'Draft not found.',
  application_action_conflict: 'This action is already recorded or is not the next step.',
  invalid_amount: 'Enter a positive AED amount with at most two decimal places within the demo limit.',
  invalid_accounts: 'Choose two different accounts.',
  transfer_unavailable: 'Transfer or account not found.',
  insufficient_funds: 'Insufficient funds in the source account.',
  destination_limit: 'The destination balance would exceed the demo limit.',
  quote_expired: 'This quote expired. Review a new transfer before confirming.',
  invalid_recipient_name: 'Enter a name of 1–80 characters without line breaks or hidden formatting.',
  invalid_recipient_reference: 'Use DEMO- followed by 1–24 letters or digits, for example DEMO-1042.',
});

function dubaiTimestamp(value) {
  return currentFormats().timestamp.format(new Date(value));
}
function calendarMonth(value) {
  return currentFormats().month.format(value);
}
function calendarDay(value) {
  return currentFormats().day.format(value);
}

function applyLanguage(value) {
  silkPayLanguage = Object.hasOwn(localeSettings, value) ? value : 'en';
  document.documentElement.lang = { en: 'en-AE', ar: 'ar-AE', fr: 'fr' }[silkPayLanguage];
  document.documentElement.dir = silkPayLanguage === 'ar' ? 'rtl' : 'ltr';
  for (const element of document.querySelectorAll('[data-locale-bound]')) {
    for (const [attribute, current] of languageBindings.get(element) ?? [])
      setDisplay(element, current, attribute);
  }
}

function initializeLanguage() {
  const select = document.getElementById('language-select');
  for (const element of document.querySelectorAll('[data-i18n], [data-i18n-label]')) {
    if (element.dataset.i18n) setDisplay(element, copy(element.dataset.i18n));
    if (element.dataset.i18nLabel) setDisplay(element, copy(element.dataset.i18nLabel), 'aria-label');
  }
  let saved;
  try {
    saved = localStorage.getItem(languageKey);
  } catch {
    /* Keep switching usable without storage. */
  }
  const url = new URL(location.href);
  const requested = url.searchParams.get('lang');
  if (url.pathname.endsWith('/bank/') && requested && Object.hasOwn(localeSettings, requested)) {
    saved = requested;
    url.searchParams.delete('lang');
    history.replaceState(history.state, '', url);
    try {
      localStorage.setItem(languageKey, saved);
    } catch {
      /* Use the requested language for this visit. */
    }
  }
  applyLanguage(saved);
  setDisplay(document.querySelector('title'), copy('SilkPay Personal'));
  select.value = silkPayLanguage;
  select.addEventListener('change', () => {
    applyLanguage(select.value);
    try {
      localStorage.setItem(languageKey, silkPayLanguage);
    } catch {
      /* Preference remains active for this page. */
    }
  });
}

initializeLanguage();
