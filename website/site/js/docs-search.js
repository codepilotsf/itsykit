(() => {
  const search = document.querySelector('.docs-search');
  const input = search.querySelector('input');
  const panel = search.querySelector('.docs-search-panel');
  const status = panel.querySelector('[role="status"]');
  const results = panel.querySelector('[role="listbox"]');
  const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
  const closeMs = parseFloat(getComputedStyle(panel).getPropertyValue('--dropdown-close-dur'));
  let closeTimer;
  let indexRequest;
  let selected = -1;

  if (!/Mac|iPhone|iPad|iPod/i.test(navigator.platform)) {
    search.querySelector('kbd').textContent = 'Ctrl K';
  }
  search.hidden = false;

  function loadIndex() {
    if (!indexRequest) {
      indexRequest = fetch('/docs-search.json').then(async response => {
        if (!response.ok) throw new Error('Search index unavailable');
        const entries = await response.json();
        return entries.map(entry => ({
          ...entry,
          heading: entry.title.toLowerCase(),
          content: (entry.guide + ' ' + entry.text).toLowerCase()
        }));
      }).catch(error => {
        indexRequest = undefined;
        throw error;
      });
    }
    return indexRequest;
  }

  function select(position) {
    results.children[selected]?.setAttribute('aria-selected', 'false');
    selected = position;
    const option = results.children[selected];
    if (option) {
      option.setAttribute('aria-selected', 'true');
      input.setAttribute('aria-activedescendant', option.id);
      // Keep the page in place while moving through the scrollable results.
      if (option.offsetTop < panel.scrollTop) panel.scrollTop = option.offsetTop;
      else if (option.offsetTop + option.offsetHeight > panel.scrollTop + panel.clientHeight) {
        panel.scrollTop = option.offsetTop + option.offsetHeight - panel.clientHeight;
      }
    } else {
      input.removeAttribute('aria-activedescendant');
    }
  }

  function open() {
    if (!panel.inert) return;
    clearTimeout(closeTimer);
    if (panel.hidden) {
      panel.hidden = false;
      // Establish the initial scale before transitioning from display: none.
      void panel.offsetWidth;
    }
    panel.classList.remove('is-closing');
    panel.classList.add('is-open');
    panel.inert = false;
    input.setAttribute('aria-expanded', 'true');
  }

  function close() {
    if (panel.inert) return;
    panel.inert = true;
    input.setAttribute('aria-expanded', 'false');
    select(-1);
    panel.classList.replace('is-open', 'is-closing');
    function finishClose() {
      panel.hidden = true;
      panel.classList.remove('is-closing');
    }
    if (reducedMotion.matches) finishClose();
    else closeTimer = setTimeout(finishClose, closeMs);
  }

  function score(entry, query, words) {
    if (entry.heading === query) return 100;
    if (entry.heading.includes(query)) return 80;
    if (!words.every(word => entry.heading.includes(word) || entry.content.includes(word))) return 0;
    return 1 + words.filter(word => entry.heading.includes(word)).length / words.length * 50
      + (entry.content.includes(query) ? 10 : 0);
  }

  async function update() {
    const query = input.value.trim().toLowerCase();
    if (!query) return close();
    select(-1);
    results.replaceChildren();
    open();
    status.textContent = 'Searching…';
    let entries;
    try {
      entries = await loadIndex();
    } catch {
      status.textContent = 'Search couldn’t load. Press Enter to retry.';
      return;
    }
    if (panel.inert || input.value.trim().toLowerCase() !== query) return;
    const words = query.split(/\s+/);
    const matches = entries.map(entry => ({ entry, score: score(entry, query, words) }))
      .filter(match => match.score > 0).sort((a, b) => b.score - a.score);
    const shown = matches.slice(0, 12);
    status.textContent = !shown.length ? 'No matching guides or sections.'
      : shown.length < matches.length ? 'Top 12 of ' + matches.length + ' results'
      : matches.length + (matches.length === 1 ? ' result' : ' results');
    results.replaceChildren(...shown.map(({ entry }, i) => {
      const link = document.createElement('a');
      link.href = entry.url;
      link.textContent = entry.title;
      link.id = 'docs-match-' + i;
      link.tabIndex = -1;
      link.setAttribute('role', 'option');
      link.setAttribute('aria-selected', 'false');
      if (entry.title !== entry.guide) {
        const guide = document.createElement('small');
        guide.textContent = entry.guide;
        link.append(guide);
      }
      return link;
    }));
    select(shown.length ? 0 : -1);
  }

  search.querySelector('.docs-search-clear').addEventListener('click', () => {
    input.value = '';
    input.focus();
    close();
  });
  input.addEventListener('input', update);
  input.addEventListener('focus', update);
  input.addEventListener('click', () => {
    if (panel.inert && input.value) update();
  });
  input.addEventListener('keydown', event => {
    if (event.isComposing || panel.inert) return;
    const count = results.children.length;
    if (count && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
      event.preventDefault();
      select((selected + (event.key === 'ArrowDown' ? 1 : -1) + count) % count);
    } else if (event.key === 'Enter') {
      event.preventDefault();
      if (selected >= 0) results.children[selected].click();
      else if (!indexRequest) update();
    } else if (event.key === 'Escape') {
      event.preventDefault();
      close();
    }
  });
  results.addEventListener('click', event => {
    if (!event.target.closest('a') || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    input.value = '';
    close();
    if (search.contains(document.activeElement)) document.activeElement.blur();
  });
  search.addEventListener('focusout', event => {
    if (!search.contains(event.relatedTarget)) close();
  });
  document.addEventListener('pointerdown', event => {
    if (!search.contains(event.target)) close();
  });
  document.addEventListener('keydown', event => {
    if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === 'k') {
      event.preventDefault();
      if (document.activeElement !== input) input.focus();
      else if (panel.inert && input.value) update();
      input.select();
    }
  });
})();
