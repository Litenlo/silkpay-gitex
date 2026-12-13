function accountDisplayLabel(entry) {
  const label = node(
    'bdi',
    entry.nickname ?? demoLabel(entry.id, entry.name),
    'account-display-label',
    'account-display-label'
  );
  return label;
}

function accountIdentifier(entry, tag = 'span', testId = 'account-row-id') {
  return node(tag, copy('Account ID: {id}', { id: entry.id }), 'secondary account-identifier', testId);
}

const nicknameControl = /[\p{Cc}\p{Bidi_Control}\u2028\u2029]/u;

function nicknameEditor(entry, label) {
  const section = node('section', undefined, 'nickname-editor', 'nickname-editor');
  const status = node('p', copy(''), 'nickname-status', 'nickname-status');
  status.setAttribute('role', 'status');
  const edit = button(copy('Edit nickname'), open, 'nickname-edit');
  edit.className = 'outline';
  edit.setAttribute('aria-expanded', 'false');
  edit.setAttribute('aria-controls', 'nickname-form');
  const editor = node('form', undefined, 'nickname-form', 'nickname-form');
  editor.id = 'nickname-form';
  editor.hidden = true;
  const original = node('p', copy('Original label: '), 'secondary');
  original.append(node('bdi', demoLabel(entry.id, entry.name)));
  const field = node('label', copy('Nickname'));
  field.htmlFor = 'account-nickname';
  const input = node('input', undefined, undefined, 'nickname-input');
  input.id = 'account-nickname';
  input.name = 'nickname';
  input.type = 'text';
  input.dir = 'auto';
  input.autocomplete = 'off';
  input.enterKeyHint = 'done';
  const hint = node('p', copy('Use 1–32 characters.'), 'secondary');
  hint.id = 'nickname-hint';
  const error = node('p', copy(''), 'field-error', 'nickname-error');
  error.id = 'nickname-error';
  error.setAttribute('role', 'alert');
  input.setAttribute('aria-describedby', hint.id);
  const save = node('button', copy('Save nickname'), undefined, 'nickname-save');
  save.type = 'submit';
  const cancel = button(copy('Cancel'), () => close(''), 'nickname-cancel');
  const reset = button(copy('Reset to original label'), () => write(null), 'nickname-reset');
  const retryWrite = button(copy('Retry'), () => write(retryValue), 'nickname-retry');
  for (const control of [cancel, reset, retryWrite]) control.className = 'outline';
  const actions = node('div', undefined, 'nickname-actions');
  actions.append(save, cancel, reset, retryWrite);
  editor.append(original, field, input, hint, error, actions);
  section.append(edit, editor, status);

  let pending = false;
  let retryValue;
  const page = currentRead;
  const route = location.hash;
  const active = () =>
    section.isConnected && currentRead === page && location.hash === route && !signOut.disabled;

  function updateError(text = '', invalid = false) {
    setDisplay(error, typeof text === 'string' ? copy(text) : text);
    input.setAttribute('aria-describedby', invalid ? `${hint.id} ${error.id}` : hint.id);
    if (invalid) input.setAttribute('aria-invalid', 'true');
    else input.removeAttribute('aria-invalid');
  }

  function focusField() {
    input.focus();
    input.scrollIntoView({ block: 'nearest' });
  }

  function open() {
    input.value = entry.nickname ?? '';
    reset.hidden = entry.nickname == null;
    retryWrite.hidden = true;
    updateError();
    setDisplay(status, copy(''));
    editor.hidden = false;
    edit.setAttribute('aria-expanded', 'true');
    edit.hidden = true;
    focusField();
  }

  function close(text) {
    editor.hidden = true;
    edit.hidden = false;
    edit.setAttribute('aria-expanded', 'false');
    setDisplay(status, typeof text === 'string' ? copy(text) : text);
    edit.focus();
  }

  function reject(text) {
    retryWrite.hidden = true;
    updateError(text, true);
    focusField();
  }

  // A single-line input strips pasted newlines before input events can see them.
  input.addEventListener('paste', (event) => {
    if (nicknameControl.test(event.clipboardData?.getData('text') ?? '')) {
      event.preventDefault();
      reject('Use a single line without control characters.');
    }
  });
  input.addEventListener('input', () => {
    retryWrite.hidden = true;
    updateError();
  });
  editor.addEventListener('submit', (event) => {
    event.preventDefault();
    const raw = input.value;
    const value = raw.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, '');
    if (nicknameControl.test(raw)) return reject('Use a single line without control characters.');
    if (!value) return reject('Enter a nickname before saving.');
    if ([...value].length > 32) return reject('Use 32 characters or fewer.');
    void write(value);
  });

  function setPending(value) {
    pending = value;
    for (const control of [input, save, cancel, reset, retryWrite]) control.disabled = value;
  }

  async function write(nickname) {
    if (pending || !active()) return;
    setPending(true);
    updateError();
    retryWrite.hidden = true;
    setDisplay(status, copy(nickname === null ? 'Restoring original label…' : 'Saving nickname…'));
    try {
      const result = await request(`/api/accounts/${encodeURIComponent(entry.id)}/nickname`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ nickname }),
        signal: page?.signal,
      });
      if (!active()) return;
      entry.nickname = result.nickname;
      setDisplay(label, result.nickname ?? demoLabel(entry.id, result.name));
      close(result.nickname === null ? 'Original label restored.' : 'Nickname saved.');
    } catch (failure) {
      if (!active()) return;
      if (failure.status === 401) return showSignIn('Your session ended. Sign in again.', true);
      setDisplay(status, copy(''));
      setPending(false);
      if (failure.status === 400 && nickname !== null) return reject(serviceErrorCopy(failure));
      updateError(
        'Could not confirm the nickname change. Retry or reopen the account to check the saved label.'
      );
      retryValue = nickname;
      retryWrite.hidden = false;
      retryWrite.focus();
    } finally {
      if (section.isConnected) setPending(false);
    }
  }
  return section;
}
