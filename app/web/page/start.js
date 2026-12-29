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
