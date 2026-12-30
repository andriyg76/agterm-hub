  // the settings and the texts, in a dialog of their own. Each change is saved as it is made
  const openPrefs = (() => {
    const TEXTS = 'Prompts for the agents', prefs = $('prefs');
    // the page itself goes by these, and it gets them at its load
    const RELOADS = ['gitea-hosts', 'autopilot-seconds', 'limits-command'];
    let had = null, group = '', editing = '', opening = '', reloads = false;
    // the lists that stand with an entry on each line, by name
    const unfolded = new Set();
    // texts he began to change and did not save, by name
    const begun = {};
    $('to-limits').hidden = !settings.limits;
    // a press takes the cursor out of no field: leaving one saves it, and the button could be drawn anew before the click
    const plain = (cls, run, ...inside) => { const b = el('button', cls, ...inside); b.type = 'button'; b.onmousedown = (e) => e.preventDefault(); b.onclick = run; return b; };

    // with the name of a text it opens at that one
    async function open(at = '') {
      if (prefs.open || busy) return;
      closeMenu();
      panel()?.hidePopover();
      prefs.replaceChildren(el('p', '', ''));
      prefs.showModal();
      try {
        had = await call('/api/settings');
        group = at ? TEXTS : group || had.options[0].group;
        drawPrefs();
        if (at) await openText(at);
      } catch (e) {
        prefs.replaceChildren(el('div', 'head', el('h2', '', 'Settings'), plain('tool', () => prefs.close(), 'Close')), el('div', 'side', el('p', 'err', e.message)));
      }
    }
    function drawPrefs() {
      const groups = [...new Set(had.options.map((o) => o.group)), TEXTS];
      const close = plain('tool close', leave);
      close.innerHTML = '<svg viewBox="0 0 16 16"><path d="M4 4l8 8M12 4l-8 8"/></svg>';
      close.setAttribute('aria-label', 'Close the settings');
      const title = el('h2', '', 'Settings');
      title.id = 'prefs-title';
      const nav = el('nav', '', ...groups.map((name) => {
        const b = plain(name === TEXTS ? 'apart' : '', async () => {
          opening = '';
          if (!await saved()) return;
          keepText();
          [group, editing] = [name, ''];
          drawPrefs();
          prefs.querySelector('nav [aria-current=true]').focus();
        }, name);
        b.setAttribute('aria-current', name === group);
        return b;
      }));
      const side = el('div', 'side');
      if (editing) drawEditor(side);
      else if (group === TEXTS) side.append(...textRows());
      else {
        const own = had.options.filter((o) => o.group === group);
        side.append(own[0].intro ? el('p', '', own[0].intro) : '', ...own.map(settingRow));
      }
      prefs.replaceChildren(el('div', 'head', title, close), nav, side, el('div', 'foot', el('span', '', 'Saved in ', el('code', '', `${had.folder}/${group === TEXTS ? 'texts' : 'config'}`))));
    }

    function settingRow(o) {
      const row = el('div', 'setting'), name = el('label', '', o.title), value = el('div', 'value'), err = el('p', 'err'), lines = unfolded.has(o.name);
      let field;
      // a list is sent as the file has it
      const typed = () => lines ? field.value.split('\n').map((x) => x.trim()).filter(Boolean).join(', ') : field.value;
      const renewRow = () => {
        // an answer before this one can have drawn the row anew
        const old = $(`set-${o.name}`)?.closest('.setting');
        if (!old) return;
        const now = settingRow(had.options.find((x) => x.name === o.name)), here = old.contains(document.activeElement);
        old.replaceWith(now);
        if (here && prefs.open) now.querySelector('input, select, textarea, [role=switch]').focus();
      };
      const save = async (to) => {
        try {
          const got = await post('/api/setting', { name: o.name, value: to }), before = had;
          had = got;
          reloads ||= RELOADS.includes(o.name);
          renewRow();
          // one setting can take a choice from another
          for (const x of had.options) if (x.name !== o.name && String(x.choices) !== String(before.options.find((y) => y.name === x.name).choices)) $(`set-${x.name}`)?.closest('.setting').replaceWith(settingRow(x));
        } catch (e) {
          err.textContent = e.message;
          if (!row.contains(err)) row.append(err);
        }
      };
      if (o.kind === 'switch') {
        field = plain('', () => save(String(o.value !== 'true')));
        field.setAttribute('role', 'switch');
        field.setAttribute('aria-checked', o.value === 'true');
      } else if (o.kind === 'choice') {
        field = el('select', '', ...o.choices.map((c) => new Option(c, c, false, c === o.value)));
        field.onchange = () => save(field.value);
      } else {
        field = el(lines ? 'textarea' : 'input');
        field.value = lines ? o.value.split(', ').join('\n') : o.value;
        field.spellcheck = false;
        field.autocomplete = 'off';
        if (o.kind === 'number') field.inputMode = 'numeric';
        if (o.example) field.placeholder = `e.g. ${lines ? o.example.replaceAll(', ', '\n') : o.example}`;
        if (lines) { row.classList.add('lines'); field.rows = Math.min(Math.max(o.value.split(', ').length + 1, 4), 16); }
        // Enter and leaving the field both come here, and only one of them saves
        row.pending = () => {
          if (typed() !== o.value && typed() !== row.sent) { row.sent = typed(); row.saving = save(typed()); }
        };
        field.onblur = row.pending;
        field.onkeydown = (e) => { if (e.key === 'Enter' && !e.isComposing && (!lines || e.metaKey)) { e.preventDefault(); row.pending(); } };
        field.oninput = () => { row.sent = undefined; err.remove(); };
      }
      field.id = `set-${o.name}`;
      name.htmlFor = field.id;
      if (o.kind === 'list') {
        row.fold = async () => {
          row.pending();
          await row.saving;
          if (err.isConnected || !prefs.open) return;
          if (lines) unfolded.delete(o.name); else unfolded.add(o.name);
          renewRow();
          startIn($(field.id));
        };
      }
      value.append(field, ...(row.fold ? [foldButton(row.fold, lines)] : []), ...(o.unit ? [el('span', 'unit', o.unit)] : []));
      if (o.own) {
        const back = plain('back', () => { row.sent = typed(); row.saving = save(null); }, 'Back to the default');
        back.title = o.default ? `The default is ${o.default}` : 'The default is empty';
        value.append(back);
      }
      if (o.name === 'project-folders' && !touch) value.append(folderButton(async () => {
        // what he typed there is saved first, since the server adds the folder to that
        row.pending();
        await row.saving;
        if (err.isConnected || !await pickFolder()) return;
        had = await call('/api/settings');
        renewRow();
      }, (e) => { err.textContent = e.message; ($(`set-${o.name}`)?.closest('.setting') ?? row).append(err); }));
      row.append(name, el('p', '', ...withDocs(o.about)), value);
      return row;
    }
    // a page of the docs that a text names is a link to it
    const withDocs = (about) => about.split(/(docs\/\w+\.md)/).map((part, i) => i % 2 ? plain('doc', () => change('/api/web', { url: `https://github.com/umputun/agterm-hub/blob/master/${part}` }), part) : part);
    // the cursor goes to the start, or a long text opens at its end
    function startIn(field) {
      field?.focus();
      field?.setSelectionRange(0, 0);
    }
    function foldButton(run, open) {
      const b = plain('tool unfold', run, '…');
      b.title = open ? 'Back to one line' : 'One entry on each line';
      b.setAttribute('aria-label', b.title);
      b.setAttribute('aria-expanded', open);
      return b;
    }
    // a dialog that closes does not make its fields say that they were left
    const savePending = () => Promise.all([...prefs.querySelectorAll('.setting')].map((row) => (row.pending?.(), row.saving)));
    // whether all that was typed is saved, or stood there with its error already: the first time he has to see it
    async function saved() {
      const told = new Set(prefs.querySelectorAll('.setting .err'));
      await savePending();
      return [...prefs.querySelectorAll('.setting .err')].every((e) => told.has(e));
    }
    async function leave() { if (await saved()) prefs.close(); }

    function textRows() {
      const rows = [el('p', '', 'What the hub tells the agents. Your own prompt takes the place of the built-in one.')];
      let last = '';
      for (const t of had.texts) {
        if (t.group !== last) rows.push(el('h3', '', last = t.group));
        const [word, cls] = had.problems[t.name] ? ['Has an error', 'err'] : t.name in begun ? ['Not saved', 'err'] : had.drifts[t.name] ? ['Built-in one changed', 'err'] : t.own ? ['Yours', ''] : ['', ''];
        rows.push(plain('text', () => openText(t.name), el('code', '', t.name.replace('texts/', '')), el('span', '', aboutText(t)), word ? el('b', cls, word) : ''));
      }
      return rows;
    }
    const aboutText = (t) => t.about.replaceAll('`', '');
    let text = null;
    async function openText(name) {
      opening = name;
      const got = await call('/api/settings-text', null, `&name=${encodeURIComponent(name)}`).catch((e) => ({ text: '', builtin: '', error: e.message }));
      // he can have gone elsewhere meanwhile
      if (!prefs.open || opening !== name) return;
      text = got;
      editing = name;
      drawPrefs();
      startIn(prefs.querySelector('textarea'));
    }
    function keepText() {
      const area = prefs.querySelector('.editing textarea');
      if (!area) return;
      if (area.value === text.text) delete begun[editing]; else begun[editing] = area.value;
    }
    function leaveText() {
      const name = editing;
      keepText();
      editing = '';
      drawTexts(name);
    }
    function drawTexts(name) {
      drawPrefs();
      [...prefs.querySelectorAll('.text')].find((b) => b.querySelector('code').textContent === name.replace('texts/', ''))?.focus();
    }
    // what is new in the built-in text since his took its place
    function driftOf(name) {
      const drift = had.drifts[name];
      if (!drift) return '';
      const since = new Date(drift.since * 1000).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' });
      return Object.assign(el('details', 'drift', el('summary', '', `The built-in prompt has changed since ${since}. Yours stays in use, and saving it ends this note`),
        el('pre', '', ...drift.diff.split('\n').map((line) => el('div', { '+': 'add', '-': 'del' }[line[0]] || '', line)))), { open: true });
    }
    function drawEditor(side) {
      const name = editing, was = text, own = had.texts.find((t) => t.name === name), area = el('textarea'), err = el('span', 'err', was.error || had.problems[name] || '');
      area.value = begun[name] ?? was.text;
      // one that cannot be read is not empty, and saving would take its place
      area.disabled = !!was.error;
      area.spellcheck = false;
      area.setAttribute('aria-label', aboutText(own));
      const save = async (value) => {
        try {
          had = await post('/api/settings-text', { name, value });
          was.text = value ?? was.builtin;
          if (value === null) area.value = was.text;
          if (value === null || begun[name] === value) delete begun[name];
          // he can have left it meanwhile, for the list or for another text
          if (editing === name && area.isConnected) leaveText();
          else if (prefs.open && group === TEXTS && !editing) drawTexts(name);
        } catch (e) {
          err.textContent = e.message;
        }
      };
      area.onkeydown = (e) => { if (e.key === 'Enter' && e.metaKey) { e.preventDefault(); save(area.value); } };
      side.classList.add('editing');
      side.append(el('p', '', el('code', '', name.replace('texts/', '')), `: ${aboutText(own)}`), driftOf(name), area,
        el('div', 'below', err, plain('tool', leaveText, 'Back'), own.own ? plain('tool', () => save(null), 'Use the built-in prompt') : '', was.error ? '' : plain('tool', () => save(area.value), 'Save', el('kbd', '', '⌘↵'))));
    }

    // Esc leads back from a text to the list and from the lines of a list to one, and only then out
    prefs.addEventListener('cancel', (e) => {
      e.preventDefault();
      const lines = prefs.querySelector('.setting.lines:focus-within');
      // one with an error he has seen lets him out, like any other field
      if (editing) leaveText(); else if (lines && !lines.querySelector('.err')) lines.fold(); else leave();
    });
    prefs.addEventListener('close', async () => {
      savePending();
      keepText();
      editing = opening = '';
      unfolded.clear();
      await queue;
      if (reloads) { keepPlace(); saveDraft(); await queue; location.reload(); return; }
      focusBox();
      drawJump(); markSeen(); markChats(); markItem();
    });
    prefs.addEventListener('keydown', (e) => {
      const step = { ArrowDown: 1, ArrowUp: -1 }[e.key], at = document.activeElement;
      if (!step || !at?.matches('nav button, .text')) return;
      const all = [...prefs.querySelectorAll(at.matches('.text') ? '.text' : 'nav button')], next = all[all.indexOf(at) + step];
      e.preventDefault();
      if (at.matches('.text')) next?.focus(); else next?.click();
    });
    $('to-settings').onclick = () => open();
    open.unsaved = () => Object.keys(begun).length > 0;
    return open;
  })();
