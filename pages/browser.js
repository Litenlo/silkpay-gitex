// This entry point is only included in the static Pages build.
window.browserBank = (() => {
  const workerURL = new URL('worker.js', document.currentScript.src);
  const persist = location.pathname.endsWith('/bank/');
  const key = 'silkpay:' + workerURL.pathname;
  const ttl = 30 * 60 * 1000;
  let worker,
    serial = 0,
    last = 0;
  const pending = new Map();
  function clear() {
    worker?.terminate();
    worker = undefined;
    for (const { reject } of pending.values()) reject(new Error('Session closed'));
    pending.clear();
    if (persist) sessionStorage.removeItem(key);
  }
  function start() {
    worker = new Worker(workerURL);
    worker.onerror = clear;
    worker.onmessage = ({ data }) => {
      const task = pending.get(data.id);
      if (!task) return;
      pending.delete(data.id);
      if (data.error) return task.reject(Error('Browser demo unavailable'));
      if (data.snapshot && persist) {
        try {
          sessionStorage.setItem(key, JSON.stringify({ ...data.snapshot, time: last }));
        } catch (error) {
          console.error(error);
          sessionStorage.removeItem(key);
        }
      }
      task.resolve(new Response(data.status === 204 ? null : data.body, { status: data.status }));
    };
  }
  return async (path, { method = 'GET', body = '', signal } = {}) => {
    const now = Date.now();
    if (path === '/api/reset') {
      clear();
      return new Response(null, { status: 204 });
    }
    if (worker && now - last >= ttl) clear();
    let snapshot;
    if (!worker && persist) {
      const saved = JSON.parse(sessionStorage.getItem(key) || 'null');
      if (saved && now - saved.time < ttl) snapshot = saved;
      else sessionStorage.removeItem(key);
    }
    // The tour checks its empty session through Go so the sign-in form
    // becomes available only once the runtime and SQLite are ready.
    if (persist && !worker && !snapshot && path === '/api/session')
      return new Response('{}', { status: 401 });
    if (!worker) start();
    last = now;
    const id = ++serial;
    return new Promise((resolve, reject) => {
      pending.set(id, { resolve, reject });
      signal?.addEventListener(
        'abort',
        () => {
          pending.delete(id);
          reject(signal.reason);
        },
        { once: true }
      );
      worker.postMessage({ id, path, method, body, snapshot, persist });
    });
  };
})();
