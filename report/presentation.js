import { base, lang, rtl, t, localize } from './locale.js';

export function setupPresentation(stopReplay, listTasks) {
  const $ = (sel) => document.querySelector(sel);
  const theatre = $('#theatre');
  const stage = $('#stage');
  const language = $('#language');
  const audio = new Audio();
  const names = { en: 'English', ar: 'العربية', fr: 'Français' };
  let plan,
    cues,
    frame,
    paused,
    finished,
    sequence = 0,
    recap = 0,
    seconds = 0;
  let clock, watchdog;
  function setIcon(selector, icon, title) {
    $(selector)
      .querySelector('use')
      .setAttribute('href', '#' + icon);
    $(selector).setAttribute('aria-label', t(title));
    $(selector).title = t(title);
  }
  function speak(cue) {
    audio.pause();
    audio.src = base + '/report/audio/' + cue.id + '.wav';
    $('#chapter').textContent =
      names[cue.lang] + '   /   ' + (cues.indexOf(cue.id) + 1) + ' ' + t('of') + ' ' + cues.length;
    $('#caption').textContent = cue.text;
    $('#caption').lang = cue.lang;
    $('#caption').dir = cue.lang === 'ar' ? 'rtl' : 'ltr';
    $('#cue').scrollTop = 0;
    $('#theatre progress').value = (cues.indexOf(cue.id) + 1) / cues.length;
    if (!paused) resumeVoice();
  }
  function resumeVoice() {
    audio.play().catch((err) => {
      if (err.name === 'AbortError' || !theatre.open) return;
      audio.muted = true;
      soundButton();
      $('#chapter').textContent += ' · ' + t('Tap sound to enable narration');
    });
  }
  function soundButton() {
    setIcon('#sound', audio.muted ? 'mute' : 'audio', audio.muted ? 'Enable narration' : 'Mute');
  }
  function clearScene() {
    sequence++;
    audio.pause();
    clearInterval(clock);
    clearTimeout(watchdog);
    stage.replaceChildren();
    frame = null;
  }
  function conclude() {
    clearScene();
    finished = true;
    setIcon('#playback', 'play', 'Replay');
    $('#chapter').textContent = 'SilkPay · GITEX GLOBAL 2026';
    $('#caption').dir = rtl ? 'rtl' : 'ltr';
    $('#caption').lang = lang;
    $('#caption').textContent = t('Presentation complete');
    $('#theatre progress').value = 1;
    stage.innerHTML = `<div class="outro">
      <div class="kicker">GITEX GLOBAL 2026</div><h2>Six agents. 41 tasks delivered.</h2>
      ${$('.stats').outerHTML}
      <p>Requirements in Center, editable designs in Pix, a Go and SQLite application, then browser and API checks. An operator verified the final build and submitted the release result.</p>
      <div class="actions"><a class="btn primary" href="/bank/" target="_blank" rel="noopener">Try SilkPay ↗</a>
      <button class="btn" id="list-end">See all 41 tasks</button><button class="btn" id="again-end">Watch again</button></div></div>`;
    localize(stage);
    $('#list-end').onclick = () => {
      theatre.close();
      listTasks();
    };
    $('#again-end').onclick = start;
  }
  function workflow() {
    const closing = plan.closing.filter((item) => cues.includes(item.id));
    if (recap === closing.length) return conclude();
    const cue = closing[recap++];
    stage.innerHTML = `<div class="outro"><div class="kicker">CodeGryphon · GITEX GLOBAL 2026</div>
      <h2>Analysis → Pix → Development → QA</h2>${$('.stats').outerHTML}</div>`;
    localize(stage);
    speak(cue);
    seconds = (cue.ms + 450) / 1000;
    let last = performance.now();
    clock = setInterval(() => {
      const now = performance.now();
      if (!paused) seconds -= (now - last) / 1000;
      last = now;
      if (seconds <= 0) {
        clearInterval(clock);
        workflow();
      }
    }, 100);
  }
  function fail() {
    clearScene();
    finished = true;
    $('#caption').dir = rtl ? 'rtl' : 'ltr';
    $('#caption').textContent = t('The interactive session stopped. Restart to open a fresh demo.');
    $('#chapter').textContent = t('Presentation interrupted');
    stage.innerHTML = '<button class="btn primary" id="retry-show">Restart presentation</button>';
    localize(stage);
    $('#retry-show').onclick = start;
    setIcon('#playback', 'play', 'Replay');
  }
  function watch() {
    clearTimeout(watchdog);
    if (!paused && frame) watchdog = setTimeout(fail, 90000);
  }
  function setPaused(pause) {
    paused = pause;
    frame?.contentWindow?.postMessage({ type: 'silkpay-pause', paused }, location.origin);
    if (paused) audio.pause();
    else if (audio.getAttribute('src') && !audio.ended) resumeVoice();
    setIcon('#playback', paused ? 'play' : 'pause', paused ? 'Resume' : 'Pause');
    watch();
  }
  async function start() {
    stopReplay();
    clearScene();
    const epoch = sequence;
    const mode = language.value;
    paused = false;
    finished = false;
    recap = 0;
    audio.removeAttribute('src');
    setIcon('#playback', 'pause', 'Pause');
    soundButton();
    $('#chapter').textContent = 'SilkPay Personal';
    $('#caption').dir = rtl ? 'rtl' : 'ltr';
    $('#caption').lang = lang;
    $('#caption').textContent = t('Opening a fresh demo…');
    $('#theatre progress').value = 0;
    if (!theatre.open) theatre.showModal();
    try {
      const data = plan || (await fetch(base + '/report/show.json').then((r) => r.json()));
      if (epoch !== sequence) return;
      // The static tour starts a fresh worker with each iframe.
      if (document.documentElement.dataset.runtime !== 'browser') {
        const reset = await fetch(base + '/tour/api/reset', { method: 'POST' });
        if (epoch !== sequence) return;
        if (!reset.ok) throw Error('reset failed');
      }
      plan = data;
      cues =
        mode === 'highlights'
          ? ['home', 'transfer', 'receipt', 'plans', 'application', 'agreement'].map((id) => lang + '-' + id)
          : Object.keys(plan.cues)
              .filter((id) => !id.endsWith('workflow') && (mode === 'all' || id.startsWith(mode + '-')))
              .concat(plan.closing.filter((c) => mode === 'all' || c.lang === mode).map((c) => c.id));
      frame = document.createElement('iframe');
      frame.title = t('SilkPay live demo');
      frame.allow = 'focus-without-user-activation';
      frame.src = base + '/tour/?mode=' + mode + '&lang=' + lang;
      stage.append(frame);
      watch();
    } catch {
      if (epoch === sequence) fail();
    }
  }
  window.addEventListener('message', (e) => {
    if (
      !frame ||
      e.source !== frame.contentWindow ||
      e.origin !== location.origin ||
      e.data?.type !== 'silkpay-walkthrough'
    )
      return;
    const { status, cue } = e.data;
    if (status === 'started' && paused) setPaused(true);
    if (status === 'cue' && cues.includes(cue)) {
      speak(plan.cues[cue]);
      watch();
    }
    if (status === 'failed') fail();
    if (status === 'finished') {
      clearScene();
      workflow();
    }
  });
  document.querySelectorAll('[data-show]').forEach(
    (button) =>
      (button.onclick = () => {
        language.value = button.dataset.show;
        start();
      })
  );
  theatre.addEventListener('close', clearScene);
  language.onchange = start;
  $('#restart').onclick = start;
  $('#playback').onclick = () => (finished ? start() : setPaused(!paused));
  $('#sound').onclick = () => {
    audio.muted = !audio.muted;
    soundButton();
    if (!audio.muted && !paused && !finished && audio.src) resumeVoice();
  };
  if (!document.fullscreenEnabled) $('#full').remove();
  else
    $('#full').onclick = async () => {
      if (document.fullscreenElement) await document.exitFullscreen();
      else await document.documentElement.requestFullscreen();
      $('#full').setAttribute(
        'aria-label',
        t(document.fullscreenElement ? 'Exit full screen' : 'Full screen')
      );
    };
  document.addEventListener('visibilitychange', () => {
    if (theatre.open && !finished && document.hidden) setPaused(true);
  });
}
