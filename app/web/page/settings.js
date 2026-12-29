  // the settings and the texts, in a dialog of their own. Each change is saved as it is made
  const openPrefs = (() => {
    const TEXTS = 'Texts for the agents', prefs = $('prefs');
    // the page itself goes by these, and it gets them at its load
    const RELOADS = ['own-owners', 'gitea-hosts', 'autopilot-seconds', 'limits-command'];
    let had = null, group = '', editing = '', reloads = false;
    // texts he began to change and did not save, by name
    const begun = {};
    $('to-limits').hidden = !settings.limits;
    const plain = (cls, run, ...inside) => { const b = el('button', cls, ...inside); b.type = 'button'; b.onclick = run; return b; };

    async function open() {
      if (prefs.open || busy) return;
      closeMenu();
      if (limitsOpen()) $('limits').hidePopover();
      prefs.replaceChildren(el('p', '', ''));
      prefs.showModal();
      try {
        had = await call('/api/settings');
        group ||= had.options[0].group;
        drawPrefs();
      } catch (e) {
        prefs.replaceChildren(el('div', 'head', el('h2', '', 'Settings'), plain('tool', () => prefs.close(), 'Close')), el('div', 'side', el('p', 'err', e.message)));
      }
    }
    function drawPrefs() {
      const groups = [...new Set(had.options.map((o) => o.group)), TEXTS];
      const close = plain('tool close', () => prefs.close());
      close.innerHTML = '<svg viewBox="0 0 16 16"><path d="M4 4l8 8M12 4l-8 8"/></svg>';
      close.setAttribute('aria-label', 'Close the settings');
      const title = el('h2', '', 'Settings');
      title.id = 'prefs-title';
      const nav = el('nav', '', ...groups.map((name) => {
        const b = plain(name === TEXTS ? 'apart' : '', () => { savePending(); keepText(); [group, editing] = [name, '']; drawPrefs(); prefs.querySelector('nav [aria-current=true]').focus(); }, name);
        b.setAttribute('aria-current', name === group);
        return b;
      }));
      const side = el('div', 'side');
      if (editing) drawEditor(side);
      else side.append(...(group === TEXTS ? textRows() : had.options.filter((o) => o.group === group).map(settingRow)));
      prefs.replaceChildren(el('div', 'head', title, close), nav, side, el('div', 'foot', el('span', '', 'Saved in ', el('code', '', `${had.folder}/${group === TEXTS ? 'texts' : 'config'}`))));
    }

    function settingRow(o) {
      const row = el('div', 'setting'), name = el('label', '', o.title), value = el('div', 'value'), err = el('p', 'err');
      let field;
      const save = async (to) => {
        try {
          had = await post('/api/setting', { name: o.name, value: to });
          reloads ||= RELOADS.includes(o.name);
          const now = settingRow(had.options.find((x) => x.name === o.name)), here = row.contains(document.activeElement);
          row.replaceWith(now);
          if (here && prefs.open) now.querySelector('input, select, [role=switch]').focus();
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
        field = el('input');
        field.value = o.value;
        field.spellcheck = false;
        field.autocomplete = 'off';
        if (o.kind === 'number') field.inputMode = 'numeric';
        if (o.kind === 'list') field.placeholder = 'one, another';
        // Enter and leaving the field both come here, and only one of them saves
        row.pending = () => { if (field.value !== o.value && field.value !== row.sent) { row.sent = field.value; save(field.value); } };
        field.onblur = row.pending;
        field.onkeydown = (e) => { if (e.key === 'Enter' && !e.isComposing) row.pending(); };
        field.oninput = () => { row.sent = undefined; err.remove(); };
      }
      field.id = `set-${o.name}`;
      name.htmlFor = field.id;
      value.append(field, ...(o.unit ? [el('span', '', o.unit)] : []));
      if (o.own) {
        const back = plain('back', () => save(null), 'Back to the default');
        back.title = o.default ? `The default is ${o.default}` : 'The default is empty';
        value.append(back);
      }
      row.append(name, el('p', '', o.about), value);
      return row;
    }
    // a dialog that closes does not make its fields say that they were left
    function savePending() { for (const row of prefs.querySelectorAll('.setting')) row.pending?.(); }

    function textRows() {
      const rows = [el('p', '', 'What the hub tells the agents. Your own text takes the place of the built-in one.')];
      let last = '';
      for (const t of had.texts) {
        if (t.group !== last) rows.push(el('h3', '', last = t.group));
        const [word, cls] = had.problems[t.name] ? ['Has an error', 'err'] : t.name in begun ? ['Not saved', 'err'] : t.own ? ['Yours', ''] : ['', ''];
        rows.push(plain('text', () => openText(t.name), el('code', '', t.name.replace('texts/', '')), el('span', '', aboutText(t)), word ? el('b', cls, word) : ''));
      }
      return rows;
    }
    const aboutText = (t) => t.about.replaceAll('`', '');
    let text = null;
    async function openText(name) {
      try {
        text = await call('/api/settings-text', null, `&name=${encodeURIComponent(name)}`);
      } catch (e) {
        text = { text: '', builtin: '', error: e.message };
      }
      if (!prefs.open) return;
      editing = name;
      drawPrefs();
      prefs.querySelector('textarea').focus();
    }
    function keepText() {
      const area = prefs.querySelector('textarea');
      if (!area) return;
      if (area.value === text.text) delete begun[editing]; else begun[editing] = area.value;
    }
    function leaveText() {
      const name = editing;
      keepText();
      editing = '';
      drawPrefs();
      [...prefs.querySelectorAll('.text')].find((b) => b.querySelector('code').textContent === name.replace('texts/', ''))?.focus();
    }
    function drawEditor(side) {
      const own = had.texts.find((t) => t.name === editing), area = el('textarea'), err = el('span', 'err', text.error || had.problems[editing] || '');
      area.value = begun[editing] ?? text.text;
      area.spellcheck = false;
      area.setAttribute('aria-label', aboutText(own));
      const save = async (value) => {
        try {
          had = await post('/api/settings-text', { name: editing, value });
          delete begun[editing];
          area.value = text.text = value ?? text.builtin;
          leaveText();
        } catch (e) {
          err.textContent = e.message;
        }
      };
      area.onkeydown = (e) => { if (e.key === 'Enter' && e.metaKey) { e.preventDefault(); save(area.value); } };
      side.classList.add('editing');
      side.append(el('p', '', el('code', '', editing.replace('texts/', '')), `: ${aboutText(own)}`), area,
        el('div', 'below', err, plain('tool', leaveText, 'Back'), own.own ? plain('tool', () => save(null), 'Use the built-in text') : '', plain('tool', () => save(area.value), 'Save', el('kbd', '', '⌘↵'))));
    }

    // Esc leads back from a text to the list, and only then out
    prefs.addEventListener('cancel', (e) => { if (editing) { e.preventDefault(); leaveText(); } });
    prefs.addEventListener('close', async () => {
      savePending();
      keepText();
      editing = '';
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
    $('to-settings').onclick = open;
    return open;
  })();
