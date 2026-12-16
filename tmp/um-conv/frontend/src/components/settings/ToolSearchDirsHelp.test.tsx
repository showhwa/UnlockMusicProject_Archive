// @vitest-environment jsdom

import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { CancellablePromise } from '@wailsio/runtime';
import { afterEach, expect, it, vi } from 'vitest';
import { Settings, ToolSearchDir, ToolSearchDirs } from '~protocol';
import { AppSnapshot, ConvertService } from '~service/convert';
import { SettingsService } from '~service/settings';
import { ConvertProvider } from '@/hooks/useConvertStore';
import { createConvertStore, type ConvertApi } from '@/lib/convertStore';
import { ToolSearchDirsHelp } from './ToolSearchDirsHelp';

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const searchDirs = new ToolSearchDirs({
  extra: [
    new ToolSearchDir({ path: '/opt/app/bin', exists: true }),
    new ToolSearchDir({ path: '/home/me/.config/um-conv/bin', exists: false }),
  ],
  path: ['/usr/local/bin', '/usr/bin', '/bin'],
});

function renderHelp(overrides: Partial<ConvertApi> = {}) {
  const getDirs = vi.fn(async () => searchDirs);
  const openDir = vi.fn(async () => undefined);
  const store = createConvertStore({
    ...ConvertService,
    ...SettingsService,
    GetState: () =>
      CancellablePromise.resolve(
        new AppSnapshot({ settingsRevision: 1, settings: new Settings() }),
      ),
    GetToolSearchDirs: getDirs as unknown as ConvertApi['GetToolSearchDirs'],
    OpenToolSearchDir: openDir as unknown as ConvertApi['OpenToolSearchDir'],
    ...overrides,
  });
  render(
    <ConvertProvider store={store}>
      <ToolSearchDirsHelp />
    </ConvertProvider>,
  );
  return { getDirs, openDir };
}

it('lists backend-provided directories and disables browse for missing ones', async () => {
  renderHelp();

  expect(await screen.findByText('/opt/app/bin')).toBeTruthy();
  const existing = screen.getByRole<HTMLButtonElement>('button', { name: '查看目录 /opt/app/bin' });
  const missing = screen.getByRole<HTMLButtonElement>('button', {
    name: '查看目录 /home/me/.config/um-conv/bin',
  });
  expect(existing.disabled).toBe(false);
  expect(missing.disabled).toBe(true);
  expect(screen.queryByText('（不存在）')).toBeNull();
});

it('strikes through a missing directory in gray and explains it on hover', async () => {
  renderHelp();

  const text = await screen.findByText('/home/me/.config/um-conv/bin');
  const missing = text.parentElement as HTMLElement;
  const missingStyle = getComputedStyle(missing);
  expect(getComputedStyle(text).textDecorationLine).toContain('line-through');
  // jsdom does not resolve CSS variables, so check the gray token class is applied.
  const grayRule = [...document.styleSheets]
    .flatMap((sheet) => [...sheet.cssRules])
    .map((rule) => rule.cssText)
    .find(
      (text) =>
        text.includes('color: var(--colorNeutralForeground3)') && !text.includes('margin-top'),
    );
  const grayClass = grayRule?.match(/\.([\w-]+)/)?.[1];
  expect(grayClass).toBeTruthy();
  expect(missing.classList.contains(grayClass as string)).toBe(true);
  expect(missingStyle.color).toBeDefined();

  fireEvent.mouseEnter(missing);
  fireEvent.pointerEnter(missing);
  expect(await screen.findByRole('tooltip')).toHaveProperty('textContent', '目录不存在');
});

it('opens a directory through the backend when browse is clicked', async () => {
  const { openDir } = renderHelp();

  fireEvent.click(await screen.findByRole('button', { name: '查看目录 /opt/app/bin' }));

  await waitFor(() => expect(openDir).toHaveBeenCalledWith('/opt/app/bin'));
});

it('shows the backend error when opening fails', async () => {
  renderHelp({
    OpenToolSearchDir: vi
      .fn()
      .mockRejectedValue(new Error('目录不存在')) as unknown as ConvertApi['OpenToolSearchDir'],
  });

  fireEvent.click(await screen.findByRole('button', { name: '查看目录 /opt/app/bin' }));

  expect(await screen.findByText('目录不存在')).toBeTruthy();
});

it('lists every PATH entry on its own line in the (i) popover', async () => {
  renderHelp();

  await screen.findByText('PATH 目录');
  expect(screen.queryByText('/usr/local/bin')).toBeNull();

  fireEvent.mouseEnter(screen.getByRole('button', { name: 'PATH 目录列表' }));

  const first = await screen.findByText('/usr/local/bin');
  const list = first.closest('ul');
  expect(list).not.toBeNull();
  expect(
    within(list as HTMLElement)
      .getAllByRole('listitem')
      .map((li) => li.textContent),
  ).toEqual(['/usr/local/bin', '/usr/bin', '/bin']);
});

it('refreshes the directory data when the window regains focus', async () => {
  const { getDirs } = renderHelp();
  await screen.findByText('/opt/app/bin');
  expect(getDirs).toHaveBeenCalledTimes(1);

  fireEvent.focus(window);

  await waitFor(() => expect(getDirs).toHaveBeenCalledTimes(2));
});
