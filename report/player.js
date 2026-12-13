(async () => {
  if (window.parent === window || !location.pathname.endsWith('/tour/')) return;
  const center = location.origin;
  const mode = new URLSearchParams(location.search).get('mode');
  const requested = new URLSearchParams(location.search).get('lang');
  const locale = ['ar', 'fr'].includes(requested) ? requested : 'en';
  const short = mode === 'highlights';
  let stopped = false;
  let frozenAt = 0,
    frozenMs = 0;
  const now = () => (stopped ? frozenAt : performance.now()) - frozenMs;
  const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
  window.addEventListener('message', (event) => {
    if (
      event.source !== parent ||
      event.origin !== center ||
      event.data?.type !== 'silkpay-pause' ||
      stopped === event.data.paused
    )
      return;
    stopped = event.data.paused;
    if (stopped) frozenAt = performance.now();
    else frozenMs += performance.now() - frozenAt;
    for (const animation of document.getAnimations()) {
      if (stopped) animation.pause();
      else if (animation.playState === 'paused') animation.play();
    }
  });
  const plan = await fetch(bankBase + '/report/show.json').then((r) => r.json());
  const steps = [];
  let active = true;
  for (const step of plan.steps) {
    if (step.id === 'sign-out') active = mode === 'all';
    if (step.id === 'language-select') active = mode === 'all' || step.value === (short ? locale : mode);
    if (short && step.id === locale + '-accounts') active = false;
    if (short && step.id === locale + '-transfer') active = true;
    if (short && step.id === locale + '-servicing') break;
    if (active) steps.push(step);
  }
  const pause = async (ms) => {
    const until = now() + ms;
    while (stopped || now() < until) await delay(stopped ? 70 : Math.max(1, until - now()));
  };
  const pace = short ? 0.79 : 1.45;
  const beat = (ms) => pause(ms * pace);
  const send = (status, cue) =>
    window.parent.postMessage({ type: 'silkpay-walkthrough', status, cue }, center);
  const choose = (id) =>
    document.querySelector(`[data-testid="${CSS.escape(id)}"]`) ?? document.getElementById(id);
  const signOut = () => choose('sign-out') ?? document.querySelector('button[data-action="logout"]');
  const language = typeof applyLanguage === 'function' ? choose('language-select') : null;
  const page = document.querySelector('main');
  const originalTranslate = page?.style.translate ?? '';
  let pageOffset = [0, 0];
  document.documentElement.classList.add('showcase-playing');
  const pointer = document.createElement('div');
  pointer.className = 'showcase-pointer';
  pointer.setAttribute('aria-hidden', 'true');
  const ripple = pointer.appendChild(document.createElement('span'));
  const arrow = pointer.appendChild(document.createElement('i'));
  arrow.className = 'showcase-pointer-tip';
  document.body.append(pointer);
  let position = [Math.min(innerWidth - 48, 95), Math.min(innerHeight - 48, 125)];
  const translate = ([x, y]) => `translate(${x}px, ${y}px)`;
  pointer.style.transform = translate(position);
  send('started');

  async function panPage(next) {
    if (!page || next.every((value, index) => Math.abs(value - pageOffset[index]) < 1)) return;
    const offset = ([x, y]) => `${x}px ${y}px`;
    const motion = page.animate([{ translate: offset(pageOffset) }, { translate: offset(next) }], {
      duration: 340 * pace,
      easing: 'ease-in-out',
      fill: 'forwards',
    });
    await motion.finished;
    page.style.translate = next.some(Boolean) ? offset(next) : originalTranslate;
    pageOffset = next;
    motion.cancel();
  }

  async function pointAt(element, field = false) {
    if (!field) await panPage([0, 0]);
    element.scrollIntoView({ block: field ? 'center' : 'nearest', inline: 'nearest', behavior: 'smooth' });
    await beat(field ? 400 : 240);
    if (field && page?.contains(element)) {
      // Center the field even when the document cannot scroll any farther.
      const bounds = element.getBoundingClientRect();
      await panPage([
        pageOffset[0] + (document.documentElement.clientWidth - bounds.width) / 2 - bounds.left,
        pageOffset[1] + (document.documentElement.clientHeight - bounds.height) / 2 - bounds.top,
      ]);
    }
    const rect = element.getBoundingClientRect();
    const inset = Math.min(22, rect.width / 2);
    const fieldX = getComputedStyle(element).direction === 'rtl' ? rect.right - inset : rect.left + inset;
    const next = [field ? fieldX : rect.left + rect.width / 2, rect.top + rect.height / 2];
    const distance = Math.hypot(next[0] - position[0], next[1] - position[1]);
    const duration = Math.max(350, Math.min(780, distance * 0.85)) * pace;
    const motion = pointer.animate([{ transform: translate(position) }, { transform: translate(next) }], {
      duration,
      easing: 'cubic-bezier(.22,.72,.23,1)',
      fill: 'forwards',
    });
    await motion.finished;
    pointer.style.transform = translate(next);
    position = next;
    motion.cancel();
    ripple.animate(
      [
        { opacity: 0.95, transform: 'scale(.35)' },
        { opacity: 0, transform: 'scale(1.5)' },
      ],
      { duration: 540 * pace, easing: 'ease-out' }
    );
  }

  async function waitFor(elements, label) {
    // Only the first session check in the browser edition may need a cold download.
    const attempts = browserRuntime && label === 'sign-in-submit' ? 650 : 100;
    for (let attempt = 0; attempt < attempts; attempt++) {
      const element = elements().find((item) => item?.getClientRects().length && !item.disabled);
      if (element && !document.querySelector('main[aria-busy="true"]')) return element;
      if (
        document.querySelector('#error:not([hidden]), #sign-in-error:not([hidden])')?.getClientRects().length
      ) {
        throw new Error('SilkPay reported an error.');
      }
      await pause(120);
    }
    throw new Error(`SilkPay did not open ${label}.`);
  }
  const visible = (id) => waitFor(() => [choose(id)], id);

  async function fill(id, value) {
    const input = await visible(id);
    await pointAt(input, true);
    input.focus({ preventScroll: true });
    await beat(180);
    if (input.tagName === 'SELECT') input.value = value;
    else {
      input.value = '';
      let typed = '';
      for (const character of value) {
        typed += character;
        input.value = typed;
        await beat(37);
      }
    }
    input.dispatchEvent(new Event('input', { bubbles: true }));
    // Apply the walkthrough's language without saving a viewer preference.
    if (input === language) applyLanguage(input.value);
    else input.dispatchEvent(new Event('change', { bubbles: true }));
    await beat(500);
  }

  async function click(id) {
    const button = await visible(id);
    await pointAt(button);
    button.focus({ preventScroll: true });
    button.click();
  }

  async function play() {
    // Keep the opening caption on screen until the bank can accept input.
    if (browserRuntime) await visible('sign-in-submit');
    if (language && language.value !== 'en') {
      language.value = 'en';
      applyLanguage('en');
    }
    const first = steps.find((step) => step.id);
    if (first) {
      const entry = await waitFor(() => [choose(first.id), signOut()], first.id);
      if (entry !== choose(first.id)) {
        await pointAt(entry);
        entry.click();
      }
    }
    let cueEndsAt = 0;
    for (const step of steps) {
      await pause(0);
      if (step.action === 'cue') {
        await pause(Math.max(0, cueEndsAt - now()));
        send('cue', step.id);
        cueEndsAt = now() + step.ms;
      }
      if (step.action === 'fill') await fill(step.id, step.value);
      if (step.action === 'click') await click(step.id);
      if (step.action === 'hold') await beat(step.ms);
      if (step.action === 'wait')
        await waitFor(
          () =>
            [choose(step.id)].filter(
              (element) => !step.text || element?.textContent.replace(/\s+/g, ' ').includes(step.text)
            ),
          step.id
        );
    }
    await pause(Math.max(0, cueEndsAt - now()));
    send('finished');
  }

  await play()
    .catch((error) => {
      console.error(error);
      send('failed');
    })
    .finally(() => {
      if (page) page.style.translate = originalTranslate;
      document.documentElement.classList.remove('showcase-playing');
    });
})();
