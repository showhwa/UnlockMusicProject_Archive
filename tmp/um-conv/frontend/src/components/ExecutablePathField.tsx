import { useCallback, type ReactElement } from 'react';
import { Field, Input, makeStyles, tokens, type FieldProps } from '@fluentui/react-components';
import { WindowConsoleRegular } from '@fluentui/react-icons';
import { Button } from '@/components/Button';
import { FileDropTarget } from '@/components/FileDropTarget';
import { InfoTip } from '@/components/InfoTip';
import { ProbePendingMessage } from '@/components/ProbePendingMessage';
import { firstFilePath } from '@/lib/fileDrop';
import type { ExecutableProbeStatus } from '@/lib/probeCache';
import type { DroppedItem, ProbeResult } from '~protocol';

export type ExecutablePathFieldProps = {
  label: string;
  hint?: FieldProps['hint'];
  value: string;
  placeholder?: string;
  dropTargetId: string;
  onValueChange: (value: string) => void;
  onSelect: () => void;
  applyPath: (path: string) => void;
  onBlur?: () => void;
  validationState?: FieldProps['validationState'];
  validationMessage?: string | ReactElement;
  probeStatus?: ExecutableProbeStatus;
  probeStartedAt?: number;
  /** When the probe succeeded, an (i) after the message reveals the resolved executable path. */
  probeResult?: ProbeResult;
};

const useStyles = makeStyles({
  root: {
    width: '100%',
  },
  pathGroup: {
    display: 'flex',
    width: '100%',
    alignItems: 'stretch',
    gap: tokens.spacingHorizontalXS,
  },
  pathInput: {
    flex: 1,
    minWidth: 0,
  },
  probeMessage: {
    display: 'inline-flex',
    alignItems: 'center',
    gap: tokens.spacingHorizontalXXS,
  },
});

export function ExecutablePathField({
  label,
  hint,
  value,
  placeholder,
  dropTargetId,
  onValueChange,
  onSelect,
  applyPath,
  onBlur,
  validationState,
  validationMessage,
  probeStatus,
  probeStartedAt,
  probeResult,
}: ExecutablePathFieldProps) {
  const styles = useStyles();
  const isPending = probeStatus === 'idle' || probeStatus === 'probing';
  const resolvedPath = !isPending && probeResult?.ok ? probeResult.path : undefined;
  const effectiveValidationState = isPending ? 'none' : validationState || 'none';

  let renderedValidationMessage: string | ReactElement | undefined;
  if (probeStatus === 'probing') {
    renderedValidationMessage = (
      <ProbePendingMessage key={probeStartedAt} startedAt={probeStartedAt} />
    );
  } else if (probeStatus === 'idle') {
    renderedValidationMessage = '未知';
  } else if (validationMessage && resolvedPath) {
    renderedValidationMessage = (
      <span className={styles.probeMessage}>
        {validationMessage}
        <InfoTip label="实际路径">{resolvedPath}</InfoTip>
      </span>
    );
  } else {
    renderedValidationMessage = validationMessage;
  }

  const onDrop = useCallback(
    (items: DroppedItem[]) => {
      const path = firstFilePath(items);
      if (path) applyPath(path);
    },
    [applyPath],
  );

  return (
    <Field
      label={label}
      hint={hint}
      className={styles.root}
      validationState={effectiveValidationState}
      validationMessage={renderedValidationMessage}
    >
      <FileDropTarget id={dropTargetId} className={styles.pathGroup} onDrop={onDrop}>
        <Input
          className={styles.pathInput}
          value={value}
          placeholder={placeholder}
          onChange={(_, data) => onValueChange(data.value)}
          onBlur={onBlur}
        />
        <Button icon={<WindowConsoleRegular />} onClick={onSelect}>
          选择
        </Button>
      </FileDropTarget>
    </Field>
  );
}
