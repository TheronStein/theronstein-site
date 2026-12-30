// static/site.js
// System: theronstein-site
// Apply the stored theme before paint. Navigation and the résumé work without JS.
const root = document.documentElement;
try {
  if (localStorage.getItem('appearance') === 'night') root.dataset.theme = 'night';
} catch { /* Storage can be disabled in a private window. */ }
root.classList.add('js');

document.addEventListener('DOMContentLoaded', () => {
  // The light follows the pointer only on the letters. Keep the name selectable.
  const motion = matchMedia('(prefers-reduced-motion: no-preference) and (hover: hover)');
  for (const name of document.querySelectorAll('.surname')) {
    name.addEventListener('pointermove', event => {
      if (!motion.matches) return;
      name.style.setProperty('--light-x', (event.clientX - name.getBoundingClientRect().left) + 'px');
    });
    name.addEventListener('pointerleave', () => name.style.removeProperty('--light-x'));
  }

  const switches = document.querySelectorAll('#theme, .sky-switch');
  function syncTheme() {
    const night = root.dataset.theme === 'night';
    for (const button of switches) {
      button.disabled = false;
      button.setAttribute('aria-pressed', String(night));
      button.title = night ? 'Switch to daytime' : 'Switch to nighttime';
    }
  }
  function toggleTheme() {
    root.dataset.theme = root.dataset.theme === 'night' ? 'day' : 'night';
    syncTheme();
    try { localStorage.setItem('appearance', root.dataset.theme); } catch { /* Use the current tab. */ }
  }
  syncTheme();
  for (const button of switches) button.addEventListener('click', toggleTheme);

  const clock = document.querySelector('#local-time');
  if (clock) {
    const formatter = new Intl.DateTimeFormat('en-US', {
      timeZone: 'America/Detroit', hour: 'numeric', minute: '2-digit', timeZoneName: 'short'
    });
    /** Update the time at the home base, including daylight saving time. */
    function tick() { clock.textContent = formatter.format(new Date()); }
    tick();
    setInterval(tick, 15000);
  }

  const categories = document.querySelectorAll('.filters a');
  if (categories.length) {
    function markCategory() {
      const active = location.hash === '#projects' ? '#projects' : '#systems';
      for (const link of categories) {
        if (link.hash === active) link.setAttribute('aria-current', 'location');
        else link.removeAttribute('aria-current');
      }
    }
    window.addEventListener('hashchange', markCategory);
    markCategory();
  }

  const search = document.querySelector('#project-search');
  if (search) {
    const buttons = [...document.querySelectorAll('[data-area]')];
    const projects = [...document.querySelectorAll('.story')].map(node => ({
      node, text: node.textContent.toLowerCase(), area: node.dataset.category
    }));
    const empty = document.querySelector('#no-results');
    const count = document.querySelector('#result-count');
    let area = '';

    function filter() {
      const terms = search.value.toLowerCase().trim().split(/\s+/);
      let matches = 0;
      for (const project of projects) {
        const found = terms.every(term => term === 'go' ? /\bgo\b/.test(project.text) : project.text.includes(term));
        project.node.hidden = !found || (area !== '' && project.area !== area);
        if (!project.node.hidden) matches++;
      }
      for (const button of buttons) {
        button.setAttribute('aria-pressed', String(button.dataset.area === area));
      }
      count.textContent = matches + (matches === 1 ? ' project' : ' projects');
      empty.hidden = matches !== 0;
    }

    function changeFilter() {
      // Keep shareable category links, but never send free-text searches to the server.
      const url = new URL(location.href);
      url.hash = '';
      if (area) url.searchParams.set('area', area);
      else url.searchParams.delete('area');
      history.replaceState(null, '', url);
      filter();
    }
    search.addEventListener('input', changeFilter);
    for (const button of buttons) button.addEventListener('click', () => {
      area = button.dataset.area;
      changeFilter();
    });
    empty.querySelector('button').addEventListener('click', () => {
      area = search.value = '';
      changeFilter();
      search.focus();
    });

    function showDestination() {
      const selected = new URLSearchParams(location.search).get('area');
      area = buttons.some(b => b.dataset.area === selected) ? selected : '';
      const target = document.getElementById(location.hash.slice(1));
      if (target?.matches('.story')) {
        if (target.dataset.category !== area) area = '';
        search.value = '';
        target.open = true;
        filter();
        target.scrollIntoView({behavior: 'instant'});
      } else {
        filter();
      }
    }
    window.addEventListener('hashchange', showDestination);
    showDestination();
  }

  const index = document.querySelector('.resume-index');
  if (index) {
    const links = [...index.querySelectorAll('a')];
    const sections = links.map(link => document.querySelector(link.hash));
    let current;
    function showSection() {
      // The final short section may never reach the top of a tall window.
      const atEnd = window.scrollY + window.innerHeight >= root.scrollHeight - 2;
      const line = Math.max(100, window.innerHeight * .23);
      const active = atEnd ? links.at(-1) : links[sections.findLastIndex(s => s.getBoundingClientRect().top <= line)];
      if (current === active) return;
      current?.removeAttribute('aria-current');
      active?.setAttribute('aria-current', 'location');
      current = active;
    }
    window.addEventListener('scroll', showSection, {passive: true});
    new ResizeObserver(showSection).observe(document.body);
    showSection();
  }

  const copy = document.querySelector('#copy');
  if (copy && navigator.clipboard) {
    copy.hidden = false;
    copy.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(document.querySelector('#email').textContent);
        copy.textContent = 'Copied!';
      } catch {
        copy.textContent = 'Select address to copy';
      }
      setTimeout(() => { copy.textContent = 'Copy email'; }, 2400);
    });
  }
});
