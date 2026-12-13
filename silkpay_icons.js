// SP-28 icon library: 24 px grid with a 2 px optical stroke.
const silkPayIcons = Object.freeze({
  home: 'M2 11l10-9 10 9M5 10v12h14V10M12 17v5',
  accounts: 'M5 5h14a3 3 0 0 1 3 3v8a3 3 0 0 1-3 3H5a3 3 0 0 1-3-3V8a3 3 0 0 1 3-3ZM2 11h20M6 15h3',
  transfers: 'M2 7h20m-5-5 5 5-5 5M22 17H2m5-5-5 5 5 5',
  receipt: 'M5 2h14v20H5zM9 8h6m-6 4h6m-6 4h3',
  equipment: 'M5 4h14a1 1 0 0 1 1 1v12H4V5a1 1 0 0 1 1-1ZM2 21h20',
  activity: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0ZM12 6v6h4',
  recipients: 'M16 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM4 21v-2a5 5 0 0 1 5-5h6a5 5 0 0 1 5 5v2',
  notifications: 'M3 17h18l-2-3V9a7 7 0 0 0-14 0v5zM9 21h6',
  back: 'M21 12H3m6-6-6 6 6 6',
  error: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0ZM12 7v6m0 4h.01',
});

function silkPayIcon(name) {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  for (const [attribute, value] of Object.entries({
    viewBox: '0 0 24 24',
    width: '24',
    height: '24',
    fill: 'none',
    stroke: 'currentColor',
    'stroke-width': '2',
    'stroke-linecap': 'round',
    'stroke-linejoin': 'round',
    'aria-hidden': 'true',
    focusable: 'false',
    class: `silk-icon${name === 'back' ? ' silk-icon-directional' : ''}`,
    'data-icon': name,
  }))
    svg.setAttribute(attribute, value);
  const path = document.createElementNS(ns, 'path');
  path.setAttribute('d', silkPayIcons[name]);
  svg.append(path);
  return svg;
}

function withSilkIcon(element, name) {
  element.classList.add('silk-icon-label');
  element.append(silkPayIcon(name));
  return element;
}

for (const element of document.querySelectorAll('[data-nav-icon]')) {
  element.prepend(silkPayIcon(element.dataset.navIcon));
}
