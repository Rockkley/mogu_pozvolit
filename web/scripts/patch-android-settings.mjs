import { readFile, writeFile } from 'node:fs/promises';

const target = new URL('../src/features/settings/SettingsScreen.tsx', import.meta.url);
let source = await readFile(target, 'utf8');

function replaceLiteral(before, after, label) {
  if (source.includes(after)) return;
  if (!source.includes(before)) {
    throw new Error('Could not apply Android settings patch: ' + label);
  }
  source = source.replace(before, after);
}

replaceLiteral(
  "import { TopBar } from '../../components/TopBar';",
  "import { TopBar } from '../../components/TopBar';\nimport { IS_OFFLINE } from '../../offline/mode';",
  'offline mode import',
);

replaceLiteral(
  '                            Email: {emailValue}',
  '                            {!IS_OFFLINE && <>Email: {emailValue}</>}',
  'email display',
);

// Hide only the security tab button in the Android local build.
if (!source.includes('{!IS_OFFLINE && (\n                    <button')) {
  const labelIndex = source.indexOf('Безопасность');
  if (labelIndex < 0) throw new Error('Could not find security tab label');
  const buttonStart = source.lastIndexOf('<button', labelIndex);
  const lineStart = source.lastIndexOf('\n', buttonStart) + 1;
  const buttonEnd = source.indexOf('</button>', labelIndex);
  if (buttonStart < 0 || buttonEnd < 0) throw new Error('Could not find security tab button');
  const blockEnd = source.indexOf('\n', buttonEnd) + 1;
  const buttonBlock = source.slice(lineStart, blockEnd).replace(/\n$/, '');
  source =
    source.slice(0, lineStart) +
    '                {!IS_OFFLINE && (\n' +
    buttonBlock +
    '\n                )}\n' +
    source.slice(blockEnd);
}

// Account linking depends on the remote service, so hide this section locally.
if (!source.includes('{!IS_OFFLINE && (\n                            <>')) {
  const marker = '                        {/* ── Telegram section';
  const start = source.indexOf(marker);
  const endMarker = '                        )}\n                    </form>';
  const end = source.indexOf(endMarker, start);
  if (start < 0 || end < 0) throw new Error('Could not find Telegram settings section');
  const block = source.slice(start, end + '                        )}'.length);
  source =
    source.slice(0, start) +
    '                        {!IS_OFFLINE && (\n                            <>\n' +
    block +
    '\n                            </>\n                        )}' +
    source.slice(end + '                        )}'.length);
}

// Local mode has no accounts to sign out from.
if (!source.includes('{!IS_OFFLINE && (\n                <>')) {
  const marker = '            {/* ── Logout — always visible';
  const start = source.indexOf(marker);
  const endTag = '            </button>';
  const buttonEnd = source.indexOf(endTag, start);
  if (start < 0 || buttonEnd < 0) throw new Error('Could not find logout button');
  const end = buttonEnd + endTag.length;
  const block = source.slice(start, end);
  source =
    source.slice(0, start) +
    '            {!IS_OFFLINE && (\n                <>\n' +
    block +
    '\n                </>\n            )}' +
    source.slice(end);
}

await writeFile(target, source, 'utf8');
console.log('Android settings patched for local mode.');
