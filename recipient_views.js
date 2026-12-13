'use strict';

function renderRecipients(entries) {
  const endpoint = '/api/recipients';
  const heading = node('h2', copy('Saved recipients'));
  const add = button(copy('Add recipient'), () => openEditor(), 'recipient-add');
  add.className = 'primary';
  const status = node('p', copy(''), 'secondary', 'recipient-status');
  status.setAttribute('role', 'status');
  const recovery = node('div', undefined, 'recipient-recovery');
  recovery.hidden = true;
  const recoveryText = node('p', copy(''), 'transfer-error');
  recoveryText.setAttribute('role', 'alert');
  const refresh = button(copy('Refresh directory'), refreshDirectory, 'recipient-refresh');
  recovery.append(recoveryText, refresh);
  const list = node('ul', undefined, 'recipient-directory', 'recipient-list');
  const directory = node('section');
  directory.append(
    heading,
    node(
      'p',
      copy('Manage synthetic recipients. Saved recipients are not transfer destinations.'),
      'secondary'
    ),
    add,
    status,
    recovery,
    list
  );

  const editor = node('form', undefined, 'transfer-form recipient-editor', 'recipient-editor');
  editor.noValidate = true;
  editor.hidden = true;
  const editorTitle = node('h2');
  editorTitle.id = 'recipient-editor-title';
  editor.setAttribute('aria-labelledby', editorTitle.id);
  const name = field('recipient-name', 'Recipient name');
  const reference = field(
    'recipient-reference',
    'Synthetic reference',
    'Use DEMO- followed by 1–24 letters or digits. Do not enter real banking details.'
  );
  reference.input.placeholder = 'DEMO-1042';
  const readOnly = node('p', copy(''), 'secondary', 'recipient-readonly-reference');
  const save = node('button', copy('Save recipient'), 'primary', 'recipient-save');
  save.type = 'submit';
  const cancel = button(copy('Cancel'), () => closeEditor(true), 'recipient-cancel');
  const editorActions = node('div', undefined, 'statement-actions');
  editorActions.append(save, cancel);
  editor.append(editorTitle, name.wrapper, reference.wrapper, readOnly, editorActions);

  const dialog = node('dialog', undefined, 'panel recipient-dialog', 'recipient-archive-dialog');
  const dialogTitle = node('h2', copy('Archive recipient?'));
  dialogTitle.id = 'recipient-archive-title';
  const identity = node('p', undefined, 'recipient-identity');
  const explanation = node(
    'p',
    copy('This removes the entry from your directory. It does not move money.'),
    'secondary'
  );
  identity.id = 'recipient-archive-identity';
  explanation.id = 'recipient-archive-description';
  dialog.setAttribute('aria-labelledby', dialogTitle.id);
  dialog.setAttribute('aria-describedby', `${identity.id} ${explanation.id}`);
  const keep = button(copy('Cancel'), cancelArchive, 'recipient-cancel-archive');
  keep.autofocus = true;
  const confirm = button(copy('Archive recipient'), archive, 'recipient-confirm-archive');
  const dialogActions = node('div', undefined, 'statement-actions');
  dialogActions.append(keep, confirm);
  dialog.append(dialogTitle, identity, explanation, dialogActions);
  const page = detail(link(copy('Back to Home'), 'home'), directory, editor, dialog);
  page.dataset.testid = 'recipient-directory';

  let editing;
  let archiving;
  let busy = false;
  let needsRefresh = false;

  let visibleEntries = [];
  const rowControls = new Map();

  function field(id, label, hint) {
    const wrapper = node('div', undefined, 'recipient-field');
    const input = node('input', undefined, 'transfer-control', id);
    input.id = id;
    input.required = true;
    const caption = node('label', label);
    caption.htmlFor = id;
    const error = node('p', copy(''), 'transfer-error', `${id}-error`);
    error.id = `${id}-error`;
    error.hidden = true;
    error.setAttribute('role', 'alert');
    wrapper.append(caption, input);
    const descriptions = [error.id];
    if (hint) {
      const note = node('p', hint, 'secondary');
      note.id = `${id}-hint`;
      descriptions.unshift(note.id);
      wrapper.append(note);
    }
    input.setAttribute('aria-describedby', descriptions.join(' '));
    wrapper.append(error);
    const result = { wrapper, input, error };
    input.addEventListener('input', () => setError(result));
    return result;
  }

  function setError(field, text = '') {
    field.error.hidden = !text;
    setDisplay(field.error, typeof text === 'string' && text ? copy(text) : text);
    if (text) field.input.setAttribute('aria-invalid', 'true');
    else field.input.removeAttribute('aria-invalid');
  }

  function syncControls() {
    add.disabled = busy || needsRefresh;
    for (const row of rowControls.values()) row.rename.disabled = row.archive.disabled = busy || needsRefresh;
    save.disabled = busy || needsRefresh;
    name.input.readOnly = reference.input.readOnly = busy;
    cancel.disabled = busy;
    // Keep a focusable control in the inert modal while the DELETE is pending.
    for (const control of [keep, confirm]) {
      if (busy) control.setAttribute('aria-disabled', 'true');
      else control.removeAttribute('aria-disabled');
    }
    refresh.disabled = busy;
  }

  function drawList() {
    visibleEntries = [...entries].sort(
      (a, b) => a.name.localeCompare(b.name, 'en', { sensitivity: 'base' }) || a.id.localeCompare(b.id)
    );
    rowControls.clear();
    const occurrences = new Map();
    const rows = visibleEntries.map((entry) => {
      // Use the immutable synthetic reference for walkthroughs; duplicates get distinct hooks.
      // API mutations and focus restoration still identify the actual record by its database ID.
      const referenceKey = entry.reference.toLowerCase();
      const occurrence = (occurrences.get(referenceKey) ?? 0) + 1;
      occurrences.set(referenceKey, occurrence);
      const selectorKey = occurrence === 1 ? referenceKey : `${referenceKey}-${occurrence}`;
      const row = node('li', undefined, 'recipient-row', `recipient-row-${selectorKey}`);
      const caption = node('div', undefined, 'recipient-identity');
      const label = node('h3', entry.name);
      label.tabIndex = -1;
      caption.append(label, node('p', entry.reference, 'secondary'));
      const controls = node('div', undefined, 'statement-actions');
      const rename = button(copy('Edit name'), () => openEditor(entry), `recipient-rename-${selectorKey}`);
      setDisplay(rename, copy('Edit name: {name}', { name: entry.name }), 'aria-label');
      const archive = button(
        copy('Archive'),
        () => {
          if (busy || needsRefresh) return;
          setDisplay(status, copy(''));
          archiving = entry;
          identity.replaceChildren(node('strong', entry.name), node('span', entry.reference, 'secondary'));
          dialog.showModal();
          keep.focus();
        },
        `recipient-archive-${selectorKey}`
      );
      setDisplay(archive, copy('Archive {name}', { name: entry.name }), 'aria-label');
      rowControls.set(entry.id, { label, rename, archive });
      controls.append(rename, archive);
      row.append(caption, controls);
      return row;
    });
    list.replaceChildren(
      ...(rows.length ? rows : [node('li', copy('No saved recipients yet.'), 'secondary', 'recipient-empty')])
    );
    syncControls();
  }

  function openEditor(entry) {
    if (busy || needsRefresh) return;
    setDisplay(status, copy(''));
    editing = entry;
    editor.reset();
    setError(name);
    setError(reference);
    setDisplay(editorTitle, copy(entry ? 'Edit recipient name' : 'Add recipient'));
    setDisplay(save, copy(entry ? 'Save name' : 'Save recipient'));
    name.input.value = entry?.name ?? '';
    reference.wrapper.hidden = reference.input.disabled = Boolean(entry);
    readOnly.hidden = !entry;
    setDisplay(
      readOnly,
      entry ? copy('Synthetic reference: {reference}', { reference: entry.reference }) : ''
    );
    editor.hidden = false;
    list.hidden = add.hidden = true;
    name.input.focus();
  }

  function closeEditor(restoreFocus) {
    const trigger = editing && rowControls.get(editing.id)?.rename;
    editing = undefined;
    editor.hidden = true;
    list.hidden = add.hidden = false;
    if (restoreFocus) (needsRefresh ? refresh : (trigger ?? add)).focus();
  }

  function cancelArchive() {
    if (busy) return;
    const trigger = rowControls.get(archiving?.id)?.archive;
    dialog.close();
    archiving = undefined;
    trigger?.focus();
  }

  dialog.addEventListener('cancel', (event) => {
    event.preventDefault();
    cancelArchive();
  });
  dialog.addEventListener('keydown', (event) => {
    if (event.key !== 'Tab') return;
    if (event.shiftKey && document.activeElement === keep) {
      event.preventDefault();
      confirm.focus();
    } else if (!event.shiftKey && document.activeElement === confirm) {
      event.preventDefault();
      keep.focus();
    }
  });

  async function refreshDirectory() {
    if (!needsRefresh || busy) return;
    busy = true;
    syncControls();
    try {
      entries = await request(endpoint);
      if (!page.isConnected) return;
      needsRefresh = false;
      recovery.hidden = true;
      drawList();
      if (editing && !rowControls.has(editing.id)) {
        closeEditor(false);
        setDisplay(status, copy('That recipient is no longer available.'));
      } else {
        setDisplay(status, copy('Directory refreshed. Review the current records before trying again.'));
      }
      list.hidden = false;
    } catch (error) {
      if (!page.isConnected) return;
      if (error.status === 401) return showSignIn('Your session ended. Sign in again.', true);
      setDisplay(
        recoveryText,
        copy('Couldn’t refresh saved recipients. Try again before making another change.')
      );
    } finally {
      busy = false;
      if (page.isConnected) {
        syncControls();
        (needsRefresh ? refresh : editor.hidden ? add : name.input).focus();
      }
    }
  }

  async function mutate(send, applied, feedback) {
    if (busy || needsRefresh) return;
    busy = true;
    setDisplay(status, copy(''));
    syncControls();
    try {
      const result = await send();
      if (!page.isConnected) return;
      busy = false;
      applied(result);
    } catch (error) {
      if (!page.isConnected) return;
      if (error.status === 401) return showSignIn('Your session ended. Sign in again.', true);
      if (error.status === 400 && feedback) {
        const field = error.code === 'invalid_recipient_reference' && !editing ? reference : feedback;
        setError(field, serviceErrorCopy(error));
        field.input.focus();
        return;
      }
      // A failed transport or backend response may follow a committed write.
      // Never enable another mutation until a fresh authoritative read succeeds.
      needsRefresh = true;

      if (dialog.open) dialog.close();
      archiving = undefined;
      recovery.hidden = false;
      setDisplay(
        recoveryText,
        copy(
          error.status === 404
            ? 'That recipient is no longer available. Refresh the directory.'
            : 'Couldn’t confirm the change. Refresh saved recipients before trying again.'
        )
      );
    } finally {
      busy = false;
      if (page.isConnected) {
        syncControls();
        if (needsRefresh) refresh.focus();
      }
    }
  }

  function archive() {
    const entry = archiving;
    if (!entry) return;
    const index = visibleEntries.findIndex(({ id }) => id === entry.id);
    mutate(
      () => request(`${endpoint}/${encodeURIComponent(entry.id)}`, { method: 'DELETE' }),
      () => {
        dialog.close();
        archiving = undefined;
        entries = entries.filter(({ id }) => id !== entry.id);
        drawList();
        setDisplay(status, copy('Recipient archived.'));
        const neighbor = visibleEntries[index] ?? visibleEntries[index - 1];
        (rowControls.get(neighbor?.id)?.label ?? add).focus();
      }
    );
  }

  editor.addEventListener('submit', (event) => {
    event.preventDefault();
    if (busy || needsRefresh) return;
    const selected = editing;
    const nameValue = name.input.value.trim();
    const referenceValue = reference.input.value.trim();
    const invalidName =
      !nameValue ||
      [...nameValue].length > 80 ||
      /[\p{Cc}\p{Cf}\p{Z}\uFFFD]/u.test(nameValue.replaceAll(' ', ''));
    const invalidReference = !selected && !/^DEMO-[A-Z0-9]{1,24}$/i.test(referenceValue);
    setError(
      name,
      invalidName ? 'Enter a name of 1–80 characters without line breaks or hidden formatting.' : ''
    );
    setError(
      reference,
      invalidReference ? 'Use DEMO- followed by 1–24 letters or digits, for example DEMO-1042.' : ''
    );
    if (invalidName || invalidReference) return (invalidName ? name : reference).input.focus();
    const payload = selected ? { name: nameValue } : { name: nameValue, reference: referenceValue };
    mutate(
      () =>
        request(selected ? `${endpoint}/${encodeURIComponent(selected.id)}` : endpoint, {
          method: selected ? 'PATCH' : 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload),
        }),
      (entry) => {
        entries = [...entries.filter(({ id }) => id !== entry.id), entry];
        closeEditor(false);
        drawList();
        setDisplay(status, copy(selected ? 'Recipient name updated.' : 'Recipient saved.'));
        rowControls.get(entry.id)?.label.focus();
      },
      name
    );
  });

  drawList();
  return page;
}
