// The worker processes requests in order, just like the single-connection server.
importScripts('wasm_exec.js', 'sql-wasm.js');
let session = '';
async function openBank(snapshot) {
  const go = new Go();
  const [SQL, wasm] = await Promise.all([
    initSqlJs({ locateFile: () => 'sql-wasm.wasm' }),
    WebAssembly.instantiateStreaming(fetch('bank.wasm'), go.importObject),
  ]);
  if (snapshot) session = snapshot.session;
  self.ledger = new SQL.Database(
    snapshot ? Uint8Array.from(atob(snapshot.db), (x) => x.charCodeAt(0)) : undefined
  );
  return new Promise((resolve, reject) => {
    self.bankReady = resolve;
    go.run(wasm.instance).then(() => reject(Error('The banking worker stopped.')), reject);
  });
}
function snapshot() {
  const bytes = ledger.export();
  ledger.exec('PRAGMA foreign_keys = ON; PRAGMA busy_timeout = 5000;');
  let payload = '';
  for (let i = 0; i < bytes.length; i += 16384)
    payload += String.fromCharCode(...bytes.subarray(i, i + 16384));
  return { session, db: btoa(payload) };
}
let initialized;
self.onmessage = async ({ data }) => {
  try {
    initialized ??= openBank(data.snapshot);
    const call = await initialized;
    const result = call(data.method, data.path, data.body, session);
    if (!result) throw Error('Invalid request');
    session = result.session ?? session;
    const save = data.method !== 'GET' && result.status < 400 && data.persist;
    self.postMessage({
      id: data.id,
      status: result.status,
      body: result.body,
      snapshot: save ? snapshot() : null,
    });
  } catch (error) {
    console.error(error);
    self.postMessage({ id: data.id, error: true });
  }
};
