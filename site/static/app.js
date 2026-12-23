{
  const tr = document.documentElement.lang === 'tr';
  const label = tr ? 'Kopyala' : 'Copy';

  // Sample output (.plain) gets no button. Copy buttons need the clipboard, so they are added only where it exists.
  if (navigator.clipboard) {
    for (const pre of document.querySelectorAll('pre:not(.plain pre)')) {
      const box = document.createElement('div');
      box.className = 'code';
      pre.replaceWith(box);
      const button = document.createElement('button');
      button.type = 'button';
      button.textContent = label;
      button.addEventListener('click', async () => {
        try {
          await navigator.clipboard.writeText(pre.textContent.trimEnd());
          button.textContent = tr ? 'Kopyalandı' : 'Copied';
        } catch {
          button.textContent = tr ? 'Kopyalanamadı' : 'Copy failed';
        }
        setTimeout(() => { button.textContent = label; }, 1500);
      });
      box.append(pre, button);
    }
  }

  // On small screens the documentation menu starts closed.
  const menu = document.querySelector('.menu');
  if (menu && matchMedia('(max-width: 860px)').matches) menu.open = false;

  // Method filter: folds Turkish letters so "sayilari" also finds "sayıları".
  const input = document.getElementById('filter');
  if (input) {
    const fold = s => s.toLocaleLowerCase('tr').replace(/ı/g, 'i').normalize('NFD').replace(/[\u0300-\u036f]/g, '');
    const count = document.getElementById('count');
    const all = count.textContent;
    const sections = [];
    for (const el of document.querySelector('article').children) {
      if (el.tagName === 'H2') sections.push({ name: fold(el.textContent), els: [el], items: [] });
      else if (sections.length) {
        const s = sections.at(-1);
        s.els.push(el);
        if (el.tagName === 'UL') {
          for (const li of el.children) {
            const code = li.firstElementChild;
            if (li.firstChild === code && /^(Get|All|List|Search|Dump)\w*\(/.test(code?.textContent ?? '')) {
              s.items.push({ li, text: fold(li.textContent) });
            }
          }
        }
      }
    }
    input.addEventListener('input', () => {
      const q = fold(input.value.trim());
      let hits = 0;
      for (const s of sections) {
        const whole = s.name.includes(q);
        let n = 0;
        for (const { li, text } of s.items) {
          const show = whole || text.includes(q);
          li.hidden = !show;
          n += show;
        }
        for (const el of s.els) el.hidden = n === 0;
        hits += n;
      }
      count.textContent = !q ? all : hits ? `${hits} metot bulundu` : 'Eşleşen metot yok. Türkçe bir ad deneyin, örneğin "durak".';
    });
  }
}
