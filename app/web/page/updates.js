  // a new version of the hub, and what it left as it was: a dot on the button of the settings while there is something to tell
  (() => {
    const LOOK_MS = 10000, SOON_MS = 1000, TYPED_MS = 60000;
    const gear = $('to-settings'), about = gear.title, over = el('div', 'limits news');
    over.id = 'update';
    over.popover = 'auto';
    over.tabIndex = -1;
    $('limits').after(over);
    let news = null, drawn = '', told = false, asked = 0, tells = false, busy = false, again = false;
    // a window can have more pages than one
    const page = Math.random().toString(36).slice(2);
    const isOpen = () => over.matches(':popover-open');
    // a press takes the cursor out of no field
    const press = (cls, run, ...inside) => { const b = el('button', cls, ...inside); b.type = 'button'; b.onmousedown = (e) => e.preventDefault(); b.onclick = run; return b; };

    let typed = 0;
    // whether he has begun something that only the page has. The server knows nothing of it, and a new version loads the page anew
    function isBegun() {
      const all = [...state.tasks, ...state.completed], open = new Set(all.map(askedIn));
      const holds = (f) => [...f.querySelectorAll('input')].some((n) => n.type === 'text' ? n.value.trim() : n.checked && n.value !== 'text');
      // what is on the review already is not lost
      const differs = (f) => Object.entries(picksIn(f, f.its)).some(([id, a]) => given(a.picks, a.text, a.none) !== f.had[id]);
      const inCard = [...forms.values()].some((f) => open.has(f.of) && (f.its ? differs(f) : holds(f)));
      // a text can fail to be saved, and an answer he only picked is saved nowhere, but goes with its question
      const inBox = loaded && Object.entries({ ...drafts, [place()]: { text: message(), picked, task: bound.task, need: picked } })
        .some(([key, d]) => d?.text && (d.picked ? all.some((t) => t.id === d.task && t.need === d.need) : d.text !== served.drafts[key]?.text));
      // a draft is saved as he pauses, but he can go on typing in the moment of a takeover
      return Date.now() - typed < TYPED_MS || inCard || inBox || overlaid() || openPrefs.unsaved();
    }
    for (const type of ['input', 'change']) {
      document.addEventListener(type, (e) => {
        if (type === 'input' && e.isTrusted && ['textarea', 'text'].includes(e.target.type)) typed = Date.now();
        if (!told && isBegun()) look();
      }, true);
    }

    async function look() {
      // one after another, or an older one could take back what this one says
      if (busy) { again = true; return; }
      busy = true;
      asked = Date.now();
      told = isBegun();
      // without an answer the server is just starting anew, or the page says so elsewhere
      const got = await call('/api/update', null, `&page=${page}${told ? '&begun=1' : ''}`).catch(() => null);
      busy = false;
      if (again) { again = false; look(); }
      if (!got) return;
      news = got;
      draw();
    }
    // begun or not is told at once, or a new version could take over in between
    setInterval(() => { if (isBegun() !== told || Date.now() - asked >= (news?.step || news?.next ? SOON_MS : LOOK_MS)) look(); }, SOON_MS);

    function draw() {
      const key = JSON.stringify(news);
      if (key === drawn) return;
      drawn = key;
      const mine = news.edited.length + news.texts.length;
      tells = !!(news.version || news.next || mine);
      const what = news.version || news.next ? `agterm-hub ${news.next || news.version} is there` : 'Files of yours that an update left as they are';
      gear.classList.toggle('tells', tells);
      gear.ariaLabel = gear.title = tells ? `${what}, ⌃I` : about;
      if (!tells && isOpen()) over.hidePopover();
      over.ariaLabel = what;
      over.replaceChildren(...(news.version || news.next ? versionPart() : []), ...(mine ? minePart() : []),
        el('div', 'row more', press('tool', () => { over.hidePopover(); openPrefs(); }, 'Settings', el('kbd', '', '⌃,'))));
      // a button that had the cursor is gone now
      if (isOpen() && document.activeElement === document.body) over.focus();
    }
    function versionPart() {
      const parts = [el('h2', '', `agterm-hub ${news.next || news.version}`, el('time', '', `you have ${news.now}`))];
      if (news.notes && (!news.next || news.next === news.version)) parts.push(el('pre', 'notes', news.notes));
      if (news.next || news.step === 'installed') return [...parts, el('p', '', 'It is on this Mac, and starts by itself once nothing is on its way here, such as an answer you have begun. Your tasks go on.')];
      if (news.command) {
        const b = press('tool', async () => { if (await copy(news.command)) b.textContent = 'Copied'; }, 'Copy');
        return [...parts, el('p', '', 'Run this in a terminal. The hub then goes on with the new version by itself:'), el('pre', 'command', news.command), el('div', 'row', b)];
      }
      if (news.step) return [...parts, el('p', 'busy', 'Homebrew installs it…')];
      return [...parts, news.failed ? el('p', 'err', `Not installed. ${news.failed}`) : '',
        el('div', 'row', press('send', install, news.failed ? 'Try again' : 'Update'), el('span', '', 'Homebrew installs it, and your tasks go on.'))].filter(Boolean);
    }
    function minePart() {
      const parts = [];
      if (news.edited.length) {
        parts.push(el('h3', '', 'You have changed these files, so they were not renewed'), ...news.edited.map((path) => el('code', 'path', path)),
          el('p', '', 'To get the new ones, delete yours and run ', el('code', '', 'agterm-hub setup')), el('div', 'row', press('tool', keep, 'Keep mine')));
      }
      if (news.texts.length) {
        parts.push(el('h3', '', 'The built-in versions of your own texts have changed'),
          ...news.texts.map((name) => press('tool own', () => { over.hidePopover(); openPrefs(name); }, name.replace('texts/', ''), el('span', '', 'See what changed'))));
      }
      return parts;
    }
    async function act(path) {
      try {
        await post(path, {});
      } catch (e) {
        over.querySelector('.err')?.remove();
        over.append(el('p', 'err', e.message));
        return;
      }
      look();
    }
    const install = () => act('/api/update'), keep = () => act('/api/update-keep');

    const toggle = () => { over.togglePopover(); if (isOpen()) look(); };
    // a click beside an open one closes it before this click comes
    let was = false;
    gear.onpointerdown = () => { was = isOpen(); };
    gear.onclick = () => { if (!tells) openPrefs(); else if (!was) toggle(); };
    over.addEventListener('toggle', () => { if (isOpen()) over.focus(); else { focusBox(); drawJump(); markSeen(); markChats(); markItem(); } });
    // what is pressed in it is not for the list or the box behind it
    over.addEventListener('keydown', (e) => { if (!(e.ctrlKey && ['Comma', 'KeyG'].includes(e.code))) e.stopPropagation(); });
    document.addEventListener('keydown', (e) => {
      const key = e.code === 'KeyI' && e.ctrlKey && !e.shiftKey && !e.altKey && !e.metaKey;
      if (e.isComposing || touch || overlaid() || menuOpen() || !key && !(e.key === 'Escape' && isOpen()) || key && !tells) return;
      e.preventDefault();
      e.stopImmediatePropagation();
      if (!e.repeat) toggle();
    }, true);
    look();
  })();
