// @vitest-environment jsdom

import { FluentProvider, webLightTheme } from '@fluentui/react-components';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { CancellablePromise } from '@wailsio/runtime';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Format, OutputProfile, Settings } from '~protocol';
import { AppSnapshot, ConvertService } from '~service/convert';
import { SettingsService } from '~service/settings';
import { ConvertProvider } from '@/hooks/useConvertStore';
import { createConvertStore } from '@/lib/convertStore';
import {
  AUDIO_QUALITY_FIELD_HINT_LOSSLESS,
  AUDIO_QUALITY_FIELD_HINT_NONE,
} from '@/settings/labels';
import { OutputProfileFields } from './OutputProfileFields';

const profiles = [
  new OutputProfile({
    id: 'mp3_cbr',
    name: 'MP3',
    description: '兼容性最好',
    isLossless: false,
    format: Format.FormatMP3,
  }),
  new OutputProfile({
    id: 'flac',
    name: 'FLAC',
    description: '无损压缩',
    isLossless: true,
    format: Format.FormatFLAC,
  }),
  new OutputProfile({
    id: 'none',
    name: '只解锁',
    description: '不进行格式转换，原汁原味',
    isLossless: false,
    format: Format.FormatNone,
  }),
];

function renderOutputFields(outputFormat = 'mp3_cbr') {
  const settings = new Settings({ outputFormat });
  const store = createConvertStore({
    ...ConvertService,
    ...SettingsService,
    GetState: () =>
      CancellablePromise.resolve(new AppSnapshot({ settingsRevision: 1, settings, profiles })),
  });

  render(
    <FluentProvider theme={webLightTheme}>
      <ConvertProvider store={store}>
        <OutputProfileFields layout="settings" />
      </ConvertProvider>
    </FluentProvider>,
  );
}

describe('OutputProfileFields', () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it('shows 只解锁 as the last output format option with its hint text', async () => {
    renderOutputFields('mp3_cbr');

    const formatDropdown = await screen.findByRole<HTMLButtonElement>('combobox', {
      name: '输出格式',
    });
    await waitFor(() => expect(formatDropdown.disabled).toBe(false));

    fireEvent.click(formatDropdown);

    const options = await screen.findAllByRole('option');
    expect(options).toHaveLength(3);
    const lastOption = options[options.length - 1];
    expect(within(lastOption).getByText('只解锁')).toBeTruthy();
    expect(within(lastOption).getByText('不进行格式转换，原汁原味')).toBeTruthy();
  });

  it('disables audio quality and shows the passthrough hint when outputFormat is none', async () => {
    renderOutputFields('none');

    const qualityDropdown = await screen.findByRole<HTMLButtonElement>('combobox', {
      name: '音频质量',
    });
    await waitFor(() => expect(qualityDropdown.disabled).toBe(true));

    expect(screen.getByText(AUDIO_QUALITY_FIELD_HINT_NONE)).toBeTruthy();
    expect(screen.queryByText(AUDIO_QUALITY_FIELD_HINT_LOSSLESS)).toBeNull();
  });
});
