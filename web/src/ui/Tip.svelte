<script lang="ts" module>
  // One tooltip for every chart. It is filled and moved by hand, so that following the pointer costs next to nothing.
  let box: HTMLElement,
    on: Element | null = null,
    text = '';
  export function hideTip() {
    if (!on) return;
    box?.classList.remove('sh');
    on = null;
  }
  function show(el: Element, x: number, y: number) {
    const t = el.getAttribute('data-tip')!;
    if (el !== on || t !== text) {
      on = el;
      text = t;
      const [head, ...rows] = t.split('\n');
      box.replaceChildren();
      const b = document.createElement('b');
      b.textContent = head;
      box.append(b);
      for (const r of rows) {
        const [c, v, l] = r.split('|'),
          d = document.createElement('div'),
          s = document.createElement('strong'),
          n = document.createElement('span');
        if (c) {
          const i = document.createElement('i');
          i.className = c;
          d.append(i);
        }
        s.textContent = v || '';
        n.textContent = l || '';
        d.append(s, n);
        box.append(d);
      }
      box.classList.add('sh');
    }
    const w = box.offsetWidth,
      h = box.offsetHeight,
      W = innerWidth,
      H = innerHeight;
    const left = x + 16 + w > W - 8 ? x - w - 16 : x + 16,
      top = y + 18 + h > H - 8 ? y - h - 14 : y + 18;
    box.style.transform = `translate(${Math.round(Math.max(8, Math.min(left, W - w - 8)))}px,${Math.round(Math.max(8, top))}px)`;
  }
  export function moveTip(e: MouseEvent) {
    const el = (e.target as Element).closest?.('[data-tip]');
    if (el?.getAttribute('data-tip')) show(el, e.clientX, e.clientY);
    else hideTip();
  }
  export function focusTip(e: FocusEvent) {
    const el = (e.target as Element).closest?.('[data-tip]');
    if (!el?.getAttribute('data-tip') || !el.matches(':focus-visible')) return;
    const b = el.getBoundingClientRect();
    show(el, b.left + b.width / 2, b.top + Math.min(b.height, 40));
  }
</script>

<div class="tip" bind:this={box} aria-hidden="true"></div>
