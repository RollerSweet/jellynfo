/* Wide charts scroll sideways on small screens. They open on the newest part: today, or the end. */
export function late(el: HTMLElement) {
  const run = () => {
    if (el.scrollWidth <= el.clientWidth || el.dataset.s) return;
    el.dataset.s = '1';
    const w = el.querySelector('.wk'),
      t = w?.querySelector<HTMLElement>('.wd.td');
    el.scrollLeft = w ? (t ? t.offsetLeft + t.offsetWidth - el.clientWidth + 34 : 0) : el.scrollWidth;
  };
  const o = new ResizeObserver(run);
  o.observe(el);
  return () => o.disconnect();
}
/* puts the cursor into a field, or a dialog, when it appears */
export function focusIt(el: HTMLElement) {
  el.focus();
  /* a field that takes the place of the one in use loses the cursor again when that one goes */
  const t = setTimeout(() => (!document.activeElement || document.activeElement === document.body) && el.focus(), 60);
  return () => clearTimeout(t);
}

/* A dialog or a panel over the page: Tab stays inside, Escape closes it, and afterwards the cursor is
   back where it was. With two of them on top of each other only the upper one listens. */
const layers: HTMLElement[] = [];
const REACH = 'a[href], button:not([tabindex="-1"]), input, select, textarea, [tabindex="0"]';
export function layer(close: () => void) {
  const back = document.activeElement as HTMLElement | null;
  return (el: HTMLElement) => {
    layers.push(el);
    const key = (e: KeyboardEvent) => {
      if (layers.at(-1) !== el) return;
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopImmediatePropagation();
        close();
      }
      if (e.key !== 'Tab') return;
      const all = [...el.querySelectorAll<HTMLElement>(REACH)].filter((x) => x.offsetParent && !(x as HTMLButtonElement).disabled),
        at = all.indexOf(document.activeElement as HTMLElement);
      if (at > 0 && at < all.length - 1) return;
      if (at === 0 && !e.shiftKey && all.length > 1) return;
      if (at > 0 && e.shiftKey) return;
      e.preventDefault();
      all.at(e.shiftKey ? -1 : 0)?.focus();
    };
    addEventListener('keydown', key, true);
    return () => {
      removeEventListener('keydown', key, true);
      layers.splice(layers.indexOf(el), 1);
      (back?.isConnected && back !== document.body ? back : layers.at(-1))?.focus();
    };
  };
}
