  // the lists of the forges before their first check, and who judges them
  const JUDGE_SETTING = { github: 'Judge for public repos', gitlab: 'Judge for GitLab' };
  // those whose first check was asked for since the load
  const looksFirst = new Set();
  const checkTitle = () => `Check again now. Judged by ${state.attention.judge}`;
  function firstLook() {
    const { forge, opened, judge } = state.attention;
    // a list can come up without a press on its tab, such as when the one he was at leaves the window
    if (!opened && view === 'attention' && !looksFirst.has(forge)) {
      looksFirst.add(forge);
      post('/api/check', { forge }).catch((e) => say(e.message, true));
    }
    return `Looking here for the first time, which can take a while. Judged by ${judge}, see the setting “${JUDGE_SETTING[forge]}”.`;
  }
