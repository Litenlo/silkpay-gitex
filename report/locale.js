// The same catalogue supplies server-rendered pages and interactive controls.
export const base = document.documentElement.dataset.base || '';
export const lang = document.documentElement.lang;
export const rtl = lang === 'ar';
export const home = base + '/' + lang + '/';
export const bankURL = base + '/bank/?lang=' + lang;
export const taskURL = (key) => home + 'artifacts/' + key.toLowerCase() + '/';
const { labels, tasks } = await fetch(base + '/report/translations.json').then((res) => res.json());
export const t = (key) => labels[key]?.[lang] ?? key;
export const translatedTitle = ({ key, title }) => tasks[key]?.title[lang] ?? title;
export const number = (n) => new Intl.NumberFormat(lang === 'ar' ? 'ar-AE' : lang).format(n);
export const timeLabel = (ms) => {
  const h = Math.floor(ms / 3600000);
  const m = String(Math.floor(ms / 60000) % 60).padStart(2, '0');
  return lang === 'fr' ? h + ' h ' + m + ' min' : rtl ? h + ' س ' + m + ' د' : h + 'h ' + m + 'm';
};

export function localize(root) {
  for (const link of root.querySelectorAll('a[href="/bank/"]')) link.href = bankURL;
  if (lang === 'en') return;
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    if (node.parentElement.closest('script, [data-original]')) continue;
    const key = node.data.trim();
    if (Object.hasOwn(labels, key)) node.data = node.data.replace(key, t(key));
  }
  for (const node of root.querySelectorAll('[aria-label],[placeholder],[alt]')) {
    for (const attr of ['aria-label', 'placeholder', 'alt']) {
      const key = node.getAttribute(attr);
      if (key && Object.hasOwn(labels, key)) node.setAttribute(attr, t(key));
    }
  }
}

export function setupLocale() {
  document.documentElement.lang = lang;
  document.documentElement.dir = rtl ? 'rtl' : 'ltr';
  const selector = document.getElementById('site-language');
  selector.value = lang;
  selector.onchange = () => {
    const target = document.querySelector('link[hreflang="' + selector.value + '"]');
    location.assign(new URL(target.href).pathname + location.hash);
  };
}
