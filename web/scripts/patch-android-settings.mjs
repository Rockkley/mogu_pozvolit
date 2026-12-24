import { readFile, writeFile } from 'node:fs/promises';

const target = new URL('../src/features/settings/SettingsScreen.tsx', import.meta.url);
let source = await readFile(target, 'utf8');

const patches = [
  [
    "import { TopBar } from '../../components/TopBar';",
    "import { TopBar } from '../../components/TopBar';\nimport { IS_OFFLINE } from '../../offline/mode';",
    'offline mode import',
  ],
  [
    '                            Email: {emailValue}',
    '                            {!IS_OFFLINE && <>Email: {emailValue}</>}',
    'email display',
  ],
  [
    `                <button
                    role="tab"
                    type="button"
                    className={`calc-tab${activeTab === 'security' ? ' active' : ''}`}
                    aria-selected={activeTab === 'security'}
                    onClick={() => setActiveTab('security')}
                >
                    Безопасность
                </button>`,
    `                {!IS_OFFLINE && (
                    <button
                        role="tab"
                        type="button"
                        className={`calc-tab${activeTab === 'security' ? ' active' : ''}`}
                        aria-selected={activeTab === 'security'}
                        onClick={() => setActiveTab('security')}
                    >
                        Безопасность
                    </button>
                )}`,
    'security tab',
  ],
  [
    `                        {/* ── Telegram section ─────────────────────────────── */}
                        <p className="settings-section-label" style={{ marginTop: 8 }}>Telegram</p>
                        {profile?.has_telegram ? (
                            <TelegramLinked
                                username={profile.telegram_username}
                                hasPassword={profile.has_password}
                                pending={telegramPending}
                                onUnlink={handleUnlinkTelegram}
                            />
                        ) : (
                            <TelegramUnlinked
                                botId={botId}
                                pending={telegramPending}
                                onAuth={handleLinkTelegram}
                            />
                        )}`,
    `                        {!IS_OFFLINE && (
                            <>
                                {/* ── Telegram section ─────────────────────────────── */}
                                <p className="settings-section-label" style={{ marginTop: 8 }}>Telegram</p>
                                {profile?.has_telegram ? (
                                    <TelegramLinked
                                        username={profile.telegram_username}
                                        hasPassword={profile.has_password}
                                        pending={telegramPending}
                                        onUnlink={handleUnlinkTelegram}
                                    />
                                ) : (
                                    <TelegramUnlinked
                                        botId={botId}
                                        pending={telegramPending}
                                        onAuth={handleLinkTelegram}
                                    />
                                )}
                            </>
                        )}`,
    'Telegram settings',
  ],
  [
    `            {/* ── Logout — always visible ──────────────────────────────────── */}
            <button className="nav-row logout-row" type="button" onClick={onLogout}>
                <span className="nav-row-label">Выйти из аккаунта</span>
                <span className="dot dot-red" />
            </button>`,
    `            {!IS_OFFLINE && (
                <>
                    {/* ── Logout — always visible in server mode ───────────────── */}
                    <button className="nav-row logout-row" type="button" onClick={onLogout}>
                        <span className="nav-row-label">Выйти из аккаунта</span>
                        <span className="dot dot-red" />
                    </button>
                </>
            )}`,
    'logout button',
  ],
];

for (const [before, after, label] of patches) {
  if (source.includes(after)) continue;
  if (!source.includes(before)) {
    throw new Error(`Could not apply Android settings patch: ${label}`);
  }
  source = source.replace(before, after);
}

await writeFile(target, source, 'utf8');
console.log('Android settings patched: account security, Telegram and logout are hidden in local mode.');
