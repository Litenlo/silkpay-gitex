(() => {
  if (!sandboxPath) return;
  for (const field of ['email', 'password']) {
    byId(field).readOnly = true;
    byId(field).autocomplete = 'off';
  }
  if (sandboxPath === '/tour') return;
  document.querySelector('.report-nav').hidden = false;
  function linkToBuild() {
    const [page, action, section, detail] = location.hash.slice(1).split('?')[0].split('/');
    const task = {
      accounts: section === 'insights' ? '22' : '06',
      transfers: '08',
      activity: '13',
      notifications: '19',
      recipients: '20',
      agreements: section === 'servicing' ? '38' : section === 'print' ? '16' : '24',
      equipment:
        action === 'compare' ? '39' : action === 'payments' ? (detail === 'estimate' ? '36' : '26') : '12',
    };
    const report = bankBase + '/' + silkPayLanguage + '/';
    document.querySelector('.report-nav a').href = report;
    byId('related').href = report + 'artifacts/sp-' + (Object.hasOwn(task, page) ? task[page] : '41') + '/';
  }
  window.addEventListener('hashchange', linkToBuild);
  byId('language-select').addEventListener('change', linkToBuild);
  linkToBuild();
  setDisplay(signIn, copy('Sign in as Amina'));
  byId('reset-demo').onclick = async () => {
    if (!confirm(translate('Reset this demo? This clears your simulated activity.'))) return;
    try {
      await request('/api/reset', { method: 'POST' });
      location.replace(bankBase + '/bank/');
    } catch {
      alert(translate('The reset failed. Please try again.'));
    }
  };
})();
