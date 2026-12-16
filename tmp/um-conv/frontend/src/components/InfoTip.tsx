import type { ReactNode } from 'react';
import {
  Popover,
  PopoverSurface,
  PopoverTrigger,
  makeStyles,
  tokens,
} from '@fluentui/react-components';
import { InfoRegular } from '@fluentui/react-icons';
import { Button } from '@/components/Button';

export type InfoTipProps = {
  /** Accessible name of the (i) button. */
  label: string;
  /** Content shown while hovering (or focusing and activating) the icon. */
  children: ReactNode;
};

const useStyles = makeStyles({
  trigger: {
    minWidth: 'auto',
    // Sit on the text line and centre the icon on it instead of the default baseline alignment.
    verticalAlign: 'middle',
    paddingTop: 0,
    paddingBottom: 0,
    height: '1.25em',
    '& .fui-Button__icon': {
      fontSize: '16px',
      height: '16px',
      width: '16px',
    },
  },
  surface: {
    maxWidth: '28rem',
    maxHeight: '12rem',
    overflowY: 'auto',
    padding: tokens.spacingVerticalS,
    fontSize: tokens.fontSizeBase200,
    overflowWrap: 'anywhere',
  },
});

/**
 * An (i) icon that reveals extra details on hover. Uses a hover popover rather than a tooltip
 * so the pointer can move into the content and scroll it when it is long.
 */
export function InfoTip({ label, children }: InfoTipProps) {
  const styles = useStyles();

  return (
    <Popover openOnHover mouseLeaveDelay={200} positioning="below-start" size="small">
      <PopoverTrigger disableButtonEnhancement>
        <Button
          variant="icon"
          className={styles.trigger}
          aria-label={label}
          icon={<InfoRegular />}
        />
      </PopoverTrigger>
      <PopoverSurface className={styles.surface}>{children}</PopoverSurface>
    </Popover>
  );
}
