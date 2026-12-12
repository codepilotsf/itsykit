(() => {
  const shell = document.querySelector('.docs-shell');
  const menus = [...shell.querySelectorAll('[data-guide-navigation]')];
  const mobileMenu = shell.querySelector('.docs-mobile');
  let article = shell.querySelector('.docs-content');
  let articleSearch = location.search;
  let chapters = [];
  let visit = 0;
  let activeTransition;

  function revealCurrentGuide(menu) {
    const current = menu.querySelector('a[aria-current="page"]');
    const scroller = menu.closest('.docs-sidebar') || menu;
    if (!current?.getClientRects().length || !scroller.clientHeight || menu.querySelector('[data-folding]')) return;
    const link = current.getBoundingClientRect();
    const top = scroller.getBoundingClientRect().top + scroller.clientTop;
    const bottom = top + scroller.clientHeight;
    if (link.top < top) scroller.scrollTop += link.top - top;
    else if (link.bottom > bottom) scroller.scrollTop += link.bottom - bottom;
  }

  const motion = matchMedia('(prefers-reduced-motion: no-preference)');
  const animations = new WeakMap();

  // Keep the contents rendered until the closing animation finishes. Measuring
  // pixels also works in browsers that cannot interpolate a details panel to auto.
  function setExpanded(panel, expanded, animate = true) {
    const details = panel instanceof HTMLDetailsElement;
    const active = animations.get(panel);
    const current = active ? active.expanded : (details ? panel.open : !panel.hidden);
    if (current === expanded) return;
    const from = panel.getBoundingClientRect().height;
    active?.animation.cancel();
    animations.delete(panel);
    delete panel.dataset.folding;
    function display(open) {
      if (details) panel.open = open;
      else panel.hidden = !open;
    }
    display(expanded);
    const to = panel.getBoundingClientRect().height;
    if (!animate || !motion.matches || !panel.animate || from === to) return;

    display(true);
    panel.dataset.folding = expanded ? 'open' : 'closed';
    const animation = panel.animate([{ height: from + 'px' }, { height: to + 'px' }], {
      duration: 250, easing: 'cubic-bezier(.22,1,.36,1)'
    });
    animations.set(panel, { expanded, animation });
    animation.onfinish = () => {
      display(expanded);
      delete panel.dataset.folding;
      animations.delete(panel);
    };
  }

  function togglePanel(panel) {
    setExpanded(panel, !(animations.get(panel)?.expanded ?? panel.open));
  }

  function updateMenus() {
    chapters = [];
    menus.forEach(menu => {
      menu.dataset.currentGuide = article.dataset.path;
      menu.querySelectorAll('[aria-current]').forEach(link => link.removeAttribute('aria-current'));
      menu.querySelectorAll('.guide-section').forEach(group => {
        const animate = menu.hasAttribute('data-ready');
        const title = group.querySelector('summary a');
        const current = title.pathname === article.dataset.path;
        let open = current;
        if (current) title.setAttribute('aria-current', 'page');
        group.querySelectorAll('[data-guide-child]').forEach(child => {
          const selected = child.pathname === article.dataset.path;
          setExpanded(child.nextElementSibling, selected, animate && group.open);
          if (selected) {
            open = true;
            child.setAttribute('aria-current', 'page');
          }
        });
        setExpanded(group, open, animate);
        group.toggleAttribute('data-current', open);
      });
      const links = [...menu.querySelectorAll('[data-current] a[href*="#"]')]
        .filter(link => link.pathname === article.dataset.path)
        .map(link => ({ link, target: document.getElementById(link.hash.slice(1)) }))
        .filter(chapter => chapter.target);
      chapters.push(links);
      // A section above the new link may still be collapsing.
      const folds = Array.from(menu.querySelectorAll('[data-folding]'), panel => animations.get(panel).animation.finished);
      Promise.allSettled(folds).then(() => requestAnimationFrame(() => revealCurrentGuide(menu)));
      menu.dataset.ready = '';
    });
    markChapter();
  }

  function markChapter() {
    const padding = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0;
    const bottom = window.scrollY > 0 && window.scrollY + innerHeight >= document.documentElement.scrollHeight - 1;
    chapters.forEach(links => {
      let active;
      for (const chapter of links) {
        const margin = parseFloat(getComputedStyle(chapter.target).scrollMarginTop) || 0;
        if (bottom || chapter.target.getBoundingClientRect().top <= padding + margin + 1) active = chapter;
      }
      for (const chapter of links) {
        if (chapter === active) chapter.link.setAttribute('aria-current', 'location');
        else chapter.link.removeAttribute('aria-current');
      }
    });
  }

  let frame;
  function scheduleChapter() {
    if (frame) return;
    frame = requestAnimationFrame(() => {
      frame = 0;
      markChapter();
    });
  }

  function pushGuideUrl(url) {
    history.replaceState({ ...history.state, guideScroll: scrollY }, '');
    history.pushState(null, '', url);
  }

  // Zjax fetches the full guide and extracts its article. Give each visit its
  // own swap target so a slower response cannot overwrite a newer selection.
  function navigate(url, { traversal = false, focusArticle = true } = {}) {
    const id = ++visit;
    const slot = document.createElement('div');
    slot.hidden = true;
    slot.id = 'guide-response-' + id;
    slot.setAttribute('z-swap', `@visit GET ${url.pathname}${url.search} .docs-content->#${slot.id}|inner`);
    document.body.append(slot);

    function fallback() {
      cleanup();
      if (id !== visit) return;
      if (traversal) location.replace(url.href);
      else location.assign(url.href);
    }
    function cleanup() {
      clearTimeout(timeout);
      observer.disconnect();
      slot.remove();
    }
    function showGuide(next) {
      if (id !== visit) return;

      if (!traversal) pushGuideUrl(url);
      article.replaceWith(next);
      article = next;
      articleSearch = url.search;
      document.title = next.dataset.title;
      const canonical = document.querySelector('link[rel="canonical"]');
      canonical.href = new URL(url.pathname, canonical.href).href;
      document.querySelector('meta[property="og:url"]').content = canonical.href;
      document.querySelectorAll('meta[property="og:title"],meta[name="twitter:title"]').forEach(meta => meta.content = document.title);
      document.querySelectorAll('meta[name="description"],meta[property="og:description"],meta[name="twitter:description"]').forEach(meta => meta.content = next.dataset.description);
      setExpanded(mobileMenu, false);
      window.Prism?.highlightAllUnder(article);
      updateMenus();
      if (focusArticle) article.focus({ preventScroll: true });
      const target = document.getElementById(url.hash.slice(1));
      if (target) target.scrollIntoView({ behavior: 'instant' });
      else window.scrollTo({ top: traversal ? history.state?.guideScroll || 0 : 0, behavior: 'instant' });
      scheduleChapter();
    }
    const observer = new MutationObserver(() => {
      const next = slot.firstElementChild;
      if (!next || next.dataset.path !== url.pathname) return fallback();
      cleanup();
      if (id !== visit) return;
      if (document.startViewTransition && matchMedia('(prefers-reduced-motion: no-preference)').matches) {
        const root = document.documentElement;
        root.classList.add('guide-transition');
        const transition = document.startViewTransition(() => showGuide(next));
        activeTransition = transition;
        transition.finished.finally(() => {
          if (activeTransition === transition) root.classList.remove('guide-transition');
        });
      } else {
        showGuide(next);
      }
    });
    observer.observe(slot, { childList: true });
    // Zjax reports HTTP errors through catchAll, but network and parse errors
    // have no completion callback. Leave a normal browser navigation as recovery.
    const timeout = setTimeout(fallback, 15000);
    slot.addEventListener('guideerror', fallback, { once: true });
    zjax.parse(slot);
    slot.dispatchEvent(new Event('visit'));
  }

  if (window.zjax) {
    // The visible swap owns the transition. The Zjax target is a hidden staging slot.
    zjax.transitions = false;
    zjax.errors.catchAll = $ => $().dispatchEvent(new Event('guideerror'));
  }
  document.addEventListener('click', event => {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return;
    const link = event.target.closest?.('a[href]');
    if (!(link instanceof HTMLAnchorElement) || (link.target && link.target.toLowerCase() !== '_self') || link.hasAttribute('download')) return;
    if (link.origin !== location.origin || (link.pathname !== '/docs' && !link.pathname.startsWith('/docs/'))) return;
    const url = new URL(link.href);
    const focusArticle = !link.closest('#docs-results');
    if (url.pathname === article.dataset.path && url.search === articleSearch) {
      visit++;
      const summary = link.closest('[data-guide-navigation] .guide-section > summary');
      if (summary && !url.hash && !location.hash) {
        event.preventDefault();
        togglePanel(summary.parentElement);
        return;
      }
      setExpanded(mobileMenu, false);
      if (url.href.includes('#')) return;
      event.preventDefault();
      if (url.href !== location.href) pushGuideUrl(url);
      if (focusArticle) article.focus({ preventScroll: true });
      window.scrollTo({ top: 0, behavior: 'instant' });
      return;
    }
    if (!window.zjax) return;
    event.preventDefault();
    navigate(url, { focusArticle });
  });
  window.addEventListener('popstate', () => {
    if ((location.pathname !== article.dataset.path || location.search !== articleSearch) && window.zjax) navigate(new URL(location.href), { traversal: true });
    else visit++;
  });
  shell.addEventListener('click', event => {
    const summary = event.target.closest('summary');
    if (event.defaultPrevented || !summary || event.target.closest('a')) return;
    if (!summary.parentElement.matches('.docs-mobile, .guide-section')) return;
    event.preventDefault();
    togglePanel(summary.parentElement);
  });
  mobileMenu.addEventListener('toggle', () => {
    if (mobileMenu.open) revealCurrentGuide(mobileMenu.querySelector('nav'));
  });
  updateMenus();
  window.addEventListener('scroll', scheduleChapter, { passive: true });
  for (const event of ['resize', 'hashchange', 'pageshow', 'load']) window.addEventListener(event, scheduleChapter);
})();
