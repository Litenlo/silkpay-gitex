const notificationPath = '/api/notifications';
let notificationVisit;
let notificationBadgeRead;
let notificationSession;
const notificationWrites = new Set();

function setNotificationBadge(count) {
  const tab = byId('notifications-tab');
  const badge = byId('notifications-badge');
  badge.hidden = count === 0;
  setDisplay(badge, count ? liveFormat(() => currentFormats().numeric.format(count)) : '');
  setDisplay(tab, count ? unreadCopy(count, true) : copy('Notifications'), 'aria-label');
}

function resetNotifications() {
  notificationSession?.abort();
  notificationSession = undefined;
  notificationBadgeRead?.abort();
  notificationBadgeRead = undefined;
  notificationWrites.clear();
  notificationVisit = undefined;
  setNotificationBadge(0);
}

async function refreshNotificationBadge() {
  if (!user || location.hash === '#notifications') return;
  notificationBadgeRead?.abort();
  const owner = user;
  const controller = new AbortController();
  notificationBadgeRead = controller;
  try {
    const { unreadCount } = await request(notificationPath, { signal: controller.signal });
    if (user === owner && !controller.signal.aborted) setNotificationBadge(unreadCount);
  } catch (error) {
    if (user === owner && !controller.signal.aborted && error.status === 401) {
      showSignIn('Your session ended. Sign in again.', true);
    }
    // Keep the last confirmed count. The inbox provides the retry for feed errors.
  }
}

function renderNotificationInbox({ items, unreadCount }) {
  setNotificationBadge(unreadCount);
  const inbox = node('section', undefined, 'notification-inbox', 'notifications-inbox');
  const heading = node('h2', copy('Notifications'), undefined, 'notifications-heading');
  heading.id = 'notifications-heading';
  inbox.setAttribute('aria-labelledby', heading.id);
  const count = node('p', unreadCopy(unreadCount), 'notification-count', 'notifications-unread-count');
  count.setAttribute('role', 'status');
  inbox.append(link(copy('Home'), 'home', 'text-link back', 'notifications-home'), heading, count);
  if (!items.length) {
    inbox.append(
      detail(
        node('h3', copy('No notifications yet'), undefined, 'notifications-empty'),
        node('p', copy('Posted transfers will appear here.'), 'secondary')
      )
    );
    return inbox;
  }
  inbox.append(node('h3', copy('Posted transfers'), 'notification-section-label'));
  const list = rows(items, (item) => {
    const reference = encodeURIComponent(item.reference);
    const alert = link(undefined, `notifications/${reference}`, 'notification-row', 'notification-row');
    alert.dataset.reference = item.reference;
    const title = node('span', undefined, 'notification-title');
    const state = node(
      'span',
      copy(item.readAt === null ? 'Unread' : 'Read'),
      item.readAt === null ? 'notification-unread' : 'secondary',
      'notification-read-state'
    );
    const source = demoLabel(item.sourceId, item.sourceName);
    const destination = demoLabel(item.destinationId, item.destinationName);
    const direction = copy('{source} → {destination}', { source, destination });
    title.append(state, node('strong', direction));
    const details = node('span', undefined, 'notification-details secondary');
    const time = node(
      'time',
      copy('{date} UAE time', { date: liveFormat(() => dubaiTimestamp(item.postedAt)) })
    );
    time.dateTime = item.postedAt;
    const referenceLabel = node('bdi', item.reference, undefined, 'notification-reference');
    referenceLabel.dir = 'ltr';
    details.append(referenceLabel, time);
    alert.append(
      title,
      node('strong', money(item.amountFils), 'notification-amount', 'notification-amount'),
      details
    );
    alert.addEventListener('click', (event) => {
      // Modified clicks still open the protected receipt, but do not mark on this page.
      if (event.button !== 0 || event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return;
      notificationVisit = { reference, unread: item.readAt === null, scroll: window.scrollY };
    });
    return alert;
  });
  list.className = 'notification-list';
  inbox.append(list);
  return inbox;
}

function loadNotificationInbox(focus) {
  notificationBadgeRead?.abort();
  const visit = notificationVisit;
  return loadPage(
    async (signal) => {
      // A quick Back must not render a snapshot taken before an in-flight read marker.
      await Promise.all(notificationWrites);
      return request(notificationPath, { signal });
    },
    renderNotificationInbox,
    'notifications',
    () => {
      if (!visit) {
        if (focus) focusContent('#notifications-heading');
        return;
      }
      notificationVisit = undefined;
      window.scrollTo(0, visit.scroll);
      const selector = `[data-reference="${CSS.escape(decodeURIComponent(visit.reference))}"]`;
      focusContent(view.querySelector(selector) ? selector : '#notifications-heading');
    }
  );
}

function loadNotificationReceipt(reference) {
  const back = 'notifications';
  return loadPage(
    (signal) => request(`/api/transfers/${reference}`, { signal }),
    (receipt) => {
      const layout = renderTransferReceipt(receipt, back);
      if (notificationVisit?.reference === reference && notificationVisit.unread) {
        const visit = notificationVisit;
        const feedback = node('aside', undefined, 'notification-marker-feedback');
        const message = node('p', copy(''), 'transfer-error', 'notification-mark-error');
        message.setAttribute('role', 'status');
        const retry = button(copy('Retry marking as read'), () => mark(), 'notification-mark-retry');
        retry.hidden = true;
        feedback.append(message, retry);
        layout.append(feedback);
        function mark() {
          if (!layout.isConnected || retry.disabled) return;
          retry.disabled = true;
          setDisplay(message, '');
          const owner = user;
          notificationSession ??= new AbortController();
          const pending = request(`${notificationPath}/${reference}/read`, {
            method: 'PUT',
            signal: notificationSession.signal,
          })
            .then(
              () => {
                if (user !== owner) return;
                visit.unread = false;
                if (document.activeElement === retry) focusContent('[data-testid="transfer-receipt"]');
                retry.hidden = true;
                refreshNotificationBadge();
              },
              (error) => {
                if (user !== owner) return;
                if (error.status === 401) showSignIn('Your session ended. Sign in again.', true);
                else if (layout.isConnected) {
                  setDisplay(
                    message,
                    copy('Could not mark this notification as read. The receipt is still available.')
                  );
                  retry.hidden = false;
                }
              }
            )
            .finally(() => {
              retry.disabled = false;
              notificationWrites.delete(pending);
            });
          notificationWrites.add(pending);
        }
        // Wait until the successful receipt is mounted before writing its marker.
        queueMicrotask(mark);
      }
      return layout;
    },
    'transfer receipt',
    '[data-testid="transfer-receipt"]',
    (error) => {
      const panel =
        error.status === 404
          ? detail(node('h2', copy('Receipt not found')))
          : unavailable('the transfer receipt', () => routePage(true));
      panel.append(
        link(copy('Back to notifications'), back, 'text-link back', 'notification-receipt-error-back')
      );
      return panel;
    }
  );
}
