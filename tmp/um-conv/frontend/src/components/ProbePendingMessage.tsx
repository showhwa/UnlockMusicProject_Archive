import { useEffect, useState } from 'react';
import { makeStyles } from '@fluentui/react-components';

const TICK_MS = 100;

export type ProbePendingMessageProps = {
  startedAt?: number;
};

const useStyles = makeStyles({
  root: {
    fontVariantNumeric: 'tabular-nums',
  },
});

function elapsedTenths(origin: number): number {
  return Math.floor(Math.max(0, Date.now() - origin) / TICK_MS);
}

/** Displays a live 0.1s elapsed timer while an executable probe is running. */
export function ProbePendingMessage({ startedAt }: ProbePendingMessageProps) {
  const styles = useStyles();
  const [fallbackOrigin] = useState(() => Date.now());
  const origin = startedAt ?? fallbackOrigin;
  const [tenths, setTenths] = useState(() => elapsedTenths(origin));

  useEffect(() => {
    setTenths(elapsedTenths(origin));
    const timer = setInterval(() => {
      setTenths(elapsedTenths(origin));
    }, TICK_MS);
    return () => clearInterval(timer);
  }, [origin]);

  return <span className={styles.root}>检测中… {(tenths / 10).toFixed(1)}s</span>;
}
