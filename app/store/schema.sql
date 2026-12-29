CREATE TABLE hubs (
    window TEXT PRIMARY KEY, machine TEXT NOT NULL, socket TEXT NOT NULL, session TEXT NOT NULL, pane TEXT NOT NULL,
    launcher TEXT NOT NULL, url TEXT NOT NULL DEFAULT ''
);

CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT, window TEXT NOT NULL, machine TEXT NOT NULL,
    session TEXT NOT NULL, pane TEXT NOT NULL, conversation TEXT NOT NULL,
    project TEXT NOT NULL, title TEXT NOT NULL, reply TEXT NOT NULL DEFAULT '',
    opened INTEGER NOT NULL DEFAULT 0, parent TEXT NOT NULL DEFAULT '', created REAL NOT NULL,
    assignment TEXT, stage TEXT NOT NULL DEFAULT '', line TEXT NOT NULL DEFAULT '', steps TEXT NOT NULL DEFAULT '',
    need INTEGER NOT NULL DEFAULT 0, asked INTEGER NOT NULL DEFAULT 0, result INTEGER NOT NULL DEFAULT 0,
    seen INTEGER NOT NULL DEFAULT 0, archived REAL NOT NULL DEFAULT 0, reported REAL NOT NULL DEFAULT 0,
    source TEXT NOT NULL DEFAULT '', quiet INTEGER NOT NULL DEFAULT 0, pace TEXT NOT NULL DEFAULT '',
    prs TEXT NOT NULL DEFAULT '', idle REAL NOT NULL DEFAULT 0, idle_since REAL NOT NULL DEFAULT 0,
    pilot INTEGER NOT NULL DEFAULT 0, origin TEXT NOT NULL DEFAULT '', flew INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX task_assignment ON tasks (window, assignment);
CREATE INDEX task_window ON tasks (window, archived);

CREATE TABLE log (
    id INTEGER PRIMARY KEY AUTOINCREMENT, window TEXT NOT NULL, machine TEXT NOT NULL, view TEXT NOT NULL,
    task INTEGER NOT NULL DEFAULT 0, author TEXT NOT NULL, kind TEXT NOT NULL, text TEXT NOT NULL,
    reply_to INTEGER NOT NULL DEFAULT 0, state TEXT NOT NULL DEFAULT 'settled', reason TEXT NOT NULL DEFAULT '',
    context TEXT NOT NULL DEFAULT '', created REAL NOT NULL, chat INTEGER NOT NULL DEFAULT 0,
    pilot INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX log_task ON log (task);
CREATE INDEX log_window ON log (window, view);

CREATE TABLE messages (
    id TEXT PRIMARY KEY, machine TEXT NOT NULL, task INTEGER, kind TEXT NOT NULL, text TEXT NOT NULL,
    session TEXT NOT NULL, pane TEXT NOT NULL, conversation TEXT NOT NULL, created REAL NOT NULL, delivered REAL,
    routes INTEGER, brief TEXT NOT NULL DEFAULT '', log INTEGER NOT NULL DEFAULT 0, need INTEGER NOT NULL DEFAULT 0,
    out INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX message_waiting ON messages (session, pane) WHERE delivered IS NULL;

CREATE TABLE drafts (
    window TEXT NOT NULL, view TEXT NOT NULL, chat INTEGER NOT NULL DEFAULT 0, text TEXT NOT NULL,
    task INTEGER NOT NULL DEFAULT 0, conversation TEXT NOT NULL DEFAULT '', need INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (window, view, chat, task)
);

CREATE TABLE chats (
    id INTEGER PRIMARY KEY AUTOINCREMENT, window TEXT NOT NULL, cleared INTEGER NOT NULL DEFAULT 0,
    seen INTEGER NOT NULL DEFAULT 0, agent TEXT NOT NULL DEFAULT ''
);

CREATE TABLE places (
    window TEXT PRIMARY KEY, view TEXT NOT NULL, task INTEGER NOT NULL, chat INTEGER NOT NULL,
    sorted INTEGER NOT NULL, tasks_sorted INTEGER NOT NULL DEFAULT 1, full_names INTEGER NOT NULL DEFAULT 1,
    github_sorted INTEGER NOT NULL DEFAULT 0, gitlab_sorted INTEGER NOT NULL DEFAULT 0, split REAL NOT NULL DEFAULT 0.5
);

-- the seconds of work up to a result, and the minutes that were really left for each one its session had said
CREATE TABLE works (result INTEGER PRIMARY KEY, net REAL NOT NULL, ratio REAL NOT NULL);

CREATE TABLE pauses (task INTEGER NOT NULL, since REAL NOT NULL, until REAL NOT NULL);
CREATE INDEX pause_task ON pauses (task);

CREATE TABLE facts (result INTEGER PRIMARY KEY, task INTEGER NOT NULL, data TEXT NOT NULL);

-- a window has a row while its switch is on
CREATE TABLE autopilot (window TEXT PRIMARY KEY);

CREATE TABLE approvals (
    review TEXT PRIMARY KEY, state TEXT NOT NULL, revision INTEGER NOT NULL DEFAULT 0, "by" TEXT NOT NULL, at REAL NOT NULL
);
