// @vitest-environment jsdom

import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { ProbeResult } from '~protocol';
import { ExecutablePathField, type ExecutablePathFieldProps } from './ExecutablePathField';

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

function renderField(props: Partial<ExecutablePathFieldProps>) {
  return render(
    <ExecutablePathField
      label="FFmpeg"
      dropTargetId="test-ffmpeg"
      value=""
      onValueChange={vi.fn()}
      onSelect={vi.fn()}
      applyPath={vi.fn()}
      {...props}
    />,
  );
}

it('shows the resolved path in an (i) popover after a successful probe', async () => {
  renderField({
    probeStatus: 'ready',
    validationMessage: '版本 7.1',
    probeResult: new ProbeResult({ ok: true, version: '7.1', path: '/opt/homebrew/bin/ffmpeg' }),
  });

  expect(screen.getByText('版本 7.1')).toBeTruthy();
  expect(screen.queryByText('/opt/homebrew/bin/ffmpeg')).toBeNull();

  fireEvent.mouseEnter(screen.getByRole('button', { name: '实际路径' }));

  expect(await screen.findByText('/opt/homebrew/bin/ffmpeg')).toBeTruthy();
});

it('omits the (i) when the probe failed or reported no path', () => {
  renderField({
    probeStatus: 'ready',
    validationState: 'error',
    validationMessage: '未找到',
    probeResult: new ProbeResult({ ok: false, error: '未找到', path: '/stale/ffmpeg' }),
  });
  expect(screen.queryByRole('button', { name: '实际路径' })).toBeNull();
  cleanup();

  renderField({
    probeStatus: 'ready',
    validationMessage: '可用',
    probeResult: new ProbeResult({ ok: true }),
  });
  expect(screen.queryByRole('button', { name: '实际路径' })).toBeNull();
});

it('shows "未知" when idle and omits stale path info', () => {
  renderField({
    probeStatus: 'idle',
    validationState: 'error',
    validationMessage: '旧错误',
    probeResult: new ProbeResult({ ok: true, version: '7.1', path: '/opt/homebrew/bin/ffmpeg' }),
  });

  expect(screen.getByText('未知')).toBeTruthy();
  expect(screen.queryByText('旧错误')).toBeNull();
  expect(screen.queryByRole('button', { name: '实际路径' })).toBeNull();
});

it('shows a 0.1s live timer while probing and clears it when ready or unmounted', () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date('2026-01-01T00:00:00.000Z'));
  const clearIntervalSpy = vi.spyOn(globalThis, 'clearInterval');

  const startedAt = Date.now();
  const { rerender, unmount } = renderField({
    probeStatus: 'probing',
    probeStartedAt: startedAt,
    probeResult: new ProbeResult({ ok: true, version: '7.1', path: '/opt/homebrew/bin/ffmpeg' }),
  });

  expect(screen.getByText('检测中… 0.0s')).toBeTruthy();
  expect(screen.queryByRole('button', { name: '实际路径' })).toBeNull();

  act(() => {
    vi.advanceTimersByTime(100);
  });
  expect(screen.getByText('检测中… 0.1s')).toBeTruthy();

  act(() => {
    vi.advanceTimersByTime(12_200);
  });
  expect(screen.getByText('检测中… 12.3s')).toBeTruthy();

  // Honors an earlier startedAt timestamp when mounted mid-probe.
  rerender(
    <ExecutablePathField
      label="FFmpeg"
      dropTargetId="test-ffmpeg"
      value=""
      onValueChange={vi.fn()}
      onSelect={vi.fn()}
      applyPath={vi.fn()}
      probeStatus="probing"
      probeStartedAt={Date.now() - 2500}
    />,
  );
  expect(screen.getByText('检测中… 2.5s')).toBeTruthy();

  const clearsBeforeReady = clearIntervalSpy.mock.calls.length;
  rerender(
    <ExecutablePathField
      label="FFmpeg"
      dropTargetId="test-ffmpeg"
      value=""
      onValueChange={vi.fn()}
      onSelect={vi.fn()}
      applyPath={vi.fn()}
      probeStatus="ready"
      validationMessage="版本 7.1"
      probeResult={new ProbeResult({ ok: true, version: '7.1', path: '/opt/homebrew/bin/ffmpeg' })}
    />,
  );
  expect(clearIntervalSpy.mock.calls.length).toBeGreaterThan(clearsBeforeReady);
  expect(screen.getByText('版本 7.1')).toBeTruthy();

  unmount();
  clearIntervalSpy.mockRestore();
});
