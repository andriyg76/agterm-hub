  // the first time he turns autopilot on anywhere, it says what that does and asks
  function turnPilot(on, then) {
    if (!on || state.autopilot_known) { then(); return; }
    if (busy) return;
    askTo('Turn on autopilot?', [[async () => {
      try { await post('/api/autopilot-known', {}); } catch (e) { refuse(e.message); return; }
      // closed meanwhile, or taken by a second press
      if (!$('stopping').open) return;
      state.autopilot_known = true;
      $('stopping').close();
      then();
    }, 'Turn it on', 'The hub does not ask this again.']], 'You can turn it off at any time.', [
      el('li', '', 'Questions get the answer the agent recommends, whatever that does: a merge, a push or a deploy too.'),
      el('li', '', 'Where it recommends none, the agent decides by itself.'),
      el('li', '', `Each question stays open for ${settings.clock} seconds first. Press anything in it, and it waits for you.`),
      el('li', '', 'Permissions still wait for you.')]);
  }

  // in the Mac's own dialog, which the server opens. Past the queue, since it can stay open for long
  const pickFolder = async () => (await call('/api/pick-folder', {})).folder;
  function folderButton(pick, failed) {
    const b = el('button', 'tool', 'Add a folder…');
    b.type = 'button';
    b.tabIndex = -1;
    b.onmousedown = (e) => e.preventDefault();
    b.onclick = async () => {
      if (b.ariaDisabled) return;
      b.ariaDisabled = 'true';
      try { await pick(); } catch (e) { failed(e); } finally { b.ariaDisabled = null; }
    };
    return b;
  }
  const addFolder = folderButton(async () => {
    say('');
    const folder = await pickFolder();
    if (folder) say(`${folder} is added`);
    await poll();
  }, (e) => say(e.message, true));

  // what an empty page says until a first task is completed
  function firstSteps() {
    return [el('h2', '', 'Give the hub a first task'),
      el('p', 'guide', 'Type what should be done in the box at the bottom, such as “add a test for the parser in app”, and press Enter. A Claude starts on it in that project, in a session of its own. What it does, asks and finishes shows here.'),
      state.found ? el('p', 'guide', `It can work in ${state.found === 1 ? 'one project' : `${state.found} projects`}: those of your open sessions, and the ones in the same folders. You can add others.`, touch ? '' : addFolder) : '',
      el('p', 'guide', 'Claude sessions that were open before the hub was set up take part once you start them again.'),
      el('p', 'guide', 'For a question that needs no work, use Chat.')];
  }
  function withProject([title, ...rest]) {
    if (state.found) return [title, ...rest];
    return [title, el('div', 'no-project', el('b', '', 'There is no project to work in yet'),
      el('p', '', `Pick a git project, or a folder that has some in it${touch ? ', in the settings on your Mac' : ''}. Those of your open sessions are found by themselves.`), touch ? '' : addFolder), ...rest];
  }
