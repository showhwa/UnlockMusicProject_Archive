// @vitest-environment jsdom

import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { CancellablePromise } from '@wailsio/runtime';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  AACEncoder,
  FFmpegSettings,
  ProbeRequest,
  ProbeResult,
  Settings,
  SettingsState,
} from '~protocol';
import { AppSnapshot, ConvertService } from '~service/convert';
import { SettingsService } from '~service/settings';
import { ConvertProvider } from '@/hooks/useConvertStore';
import { createConvertStore, type ConvertApi } from '@/lib/convertStore';
import { FFmpegField } from './FFmpegField';

function setupFFmpegField(initialPath = 'ffmpeg') {
  const pendingByPath = new Map<string, Array<(result: ProbeResult) => void>>();
  const probe = vi.fn(
    (req: ProbeRequest) =>
      new Promise<ProbeResult>((resolve) => {
        const list = pendingByPath.get(req.path) ?? [];
        list.push(resolve);
        pendingByPath.set(req.path, list);
      }),
  );
  const resolveProbe = (path: string, result: ProbeResult) => {
    const list = pendingByPath.get(path);
    const resolve = list?.shift();
    if (!resolve) throw new Error(`No pending probe for path: ${path}`);
    resolve(result);
  };
  const settings = new Settings({
    ffmpeg: new FFmpegSettings({ path: initialPath }),
  });
  const patchSettings = vi.fn(
    async (patch: { ffmpeg?: { path?: string } }) =>
      new SettingsState({
        revision: 2,
        settings: new Settings({
          ...settings,
          ffmpeg: new FFmpegSettings({ ...settings.ffmpeg, ...patch.ffmpeg }),
        }),
      }),
  );
  const store = createConvertStore({
    ...ConvertService,
    ...SettingsService,
    GetState: () => CancellablePromise.resolve(new AppSnapshot({ settingsRevision: 1, settings })),
    ProbeExecutable: probe as unknown as ConvertApi['ProbeExecutable'],
    PatchSettings: patchSettings as unknown as ConvertApi['PatchSettings'],
  });
  render(
    <ConvertProvider store={store}>
      <FFmpegField />
    </ConvertProvider>,
  );
  return { probe, pendingByPath, resolveProbe };
}

describe('FFmpegField', () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it('shows probing timer, unknown placeholder on unprobed draft, and hides stale encoders while re-probing', async () => {
    const { pendingByPath, resolveProbe } = setupFFmpegField('ffmpeg');

    await waitFor(() => expect(pendingByPath.get('ffmpeg')?.length).toBe(1));
    expect(screen.getByText(/检测中… \d+\.\ds/)).toBeTruthy();

    act(() =>
      resolveProbe(
        'ffmpeg',
        new ProbeResult({
          ok: true,
          version: '7.1',
          path: '/opt/homebrew/bin/ffmpeg',
          encoders: [AACEncoder.AACEncoderAT],
        }),
      ),
    );

    await waitFor(() => expect(screen.getByText(/版本 7\.1/)).toBeTruthy());
    expect(screen.getByText(AACEncoder.AACEncoderAT)).toBeTruthy();

    // Editing to an unprobed path switches immediately to "未知" and hides encoders.
    const input = screen.getByPlaceholderText('留空则自动查找');
    fireEvent.change(input, { target: { value: '/custom/ffmpeg' } });
    expect(screen.getByText('未知')).toBeTruthy();
    expect(screen.queryByText(AACEncoder.AACEncoderAT)).toBeNull();

    // Blurring commits and triggers a fresh probe.
    fireEvent.blur(input);
    await waitFor(() => expect(pendingByPath.get('/custom/ffmpeg')?.length).toBe(1));
    expect(screen.getByText(/检测中… \d+\.\ds/)).toBeTruthy();
    expect(screen.queryByText(AACEncoder.AACEncoderAT)).toBeNull();

    act(() =>
      resolveProbe(
        '/custom/ffmpeg',
        new ProbeResult({
          ok: true,
          version: '8.0',
          path: '/custom/ffmpeg',
          encoders: [AACEncoder.AACEncoderAAC],
        }),
      ),
    );
    await waitFor(() => expect(screen.getByText(/版本 8\.0/)).toBeTruthy());
    expect(screen.getByText(AACEncoder.AACEncoderAAC)).toBeTruthy();
  });
});
