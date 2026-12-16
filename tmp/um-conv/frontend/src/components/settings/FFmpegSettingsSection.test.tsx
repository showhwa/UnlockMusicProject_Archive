// @vitest-environment jsdom

import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { CancellablePromise } from '@wailsio/runtime';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { FFmpegSettings, ProbeResult, Settings, SettingsState } from '~protocol';
import { AppSnapshot, ConvertService } from '~service/convert';
import { SettingsService } from '~service/settings';
import { ConvertProvider } from '@/hooks/useConvertStore';
import { createConvertStore, type ConvertApi } from '@/lib/convertStore';
import { FFmpegSettingsSection } from './FFmpegSettingsSection';

function renderSection(aacWithVBR = true) {
  let currentSettings = new Settings({
    ffmpeg: new FFmpegSettings({ path: 'ffmpeg', aacWithVBR }),
  });
  let revision = 1;
  const probe = vi.fn(async () => new ProbeResult({ ok: true, version: '7.1' }));
  const patchSettings = vi.fn(async (patch: { ffmpeg?: Partial<FFmpegSettings> }) => {
    revision += 1;
    currentSettings = new Settings({
      ...currentSettings,
      ffmpeg: new FFmpegSettings({ ...currentSettings.ffmpeg, ...patch.ffmpeg }),
    });
    return new SettingsState({
      revision,
      settings: currentSettings,
    });
  });
  const store = createConvertStore({
    ...ConvertService,
    ...SettingsService,
    GetState: () =>
      CancellablePromise.resolve(
        new AppSnapshot({ settingsRevision: 1, settings: currentSettings }),
      ),
    ProbeExecutable: probe as unknown as ConvertApi['ProbeExecutable'],
    PatchSettings: patchSettings as unknown as ConvertApi['PatchSettings'],
  });
  render(
    <ConvertProvider store={store}>
      <FFmpegSettingsSection />
    </ConvertProvider>,
  );
  return { patchSettings };
}

describe('FFmpegSettingsSection', () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it('renders simplified VBR switch label and patches aacWithVBR on toggle', async () => {
    const { patchSettings } = renderSection(true);
    const vbrSwitch = await screen.findByRole<HTMLInputElement>('switch', {
      name: 'AAC: 使用动态码率 (VBR)',
    });

    expect(vbrSwitch.checked).toBe(true);
    expect(screen.queryByText(/aac_at \/ libfdk_aac 编码器：/)).toBeNull();

    fireEvent.click(vbrSwitch);

    await waitFor(() =>
      expect(patchSettings).toHaveBeenCalledWith({ ffmpeg: { aacWithVBR: false } }),
    );
  });

  it('shows encoder support note in (i) popover on hover without toggling the switch', async () => {
    const { patchSettings } = renderSection(true);
    const vbrSwitch = await screen.findByRole<HTMLInputElement>('switch', {
      name: 'AAC: 使用动态码率 (VBR)',
    });
    const infoButton = screen.getByRole('button', { name: '动态码率 (VBR) 说明' });

    fireEvent.mouseEnter(infoButton);

    expect(
      await screen.findByText(
        '该设置对 FFmpeg 实现的 aac 编码器无效，仅在使用 aac_at 或 libfdk_aac 时生效。',
      ),
    ).toBeTruthy();

    fireEvent.click(infoButton);
    expect(vbrSwitch.checked).toBe(true);
    expect(patchSettings).not.toHaveBeenCalled();
  });
});
