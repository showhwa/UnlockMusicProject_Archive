import { useCallback, useEffect, useRef, useState } from 'react';
import { Body1, Caption1, Field, Tooltip, makeStyles, tokens } from '@fluentui/react-components';
import { FolderOpenRegular } from '@fluentui/react-icons';
import { Button } from '@/components/Button';
import { InfoTip } from '@/components/InfoTip';
import { useConvertSelector } from '@/hooks/useConvertStore';
import type { ToolSearchDir, ToolSearchDirs } from '~protocol';

const useStyles = makeStyles({
  root: {
    display: 'flex',
    flexDirection: 'column',
    gap: tokens.spacingVerticalS,
  },
  list: {
    display: 'flex',
    flexDirection: 'column',
    gap: tokens.spacingVerticalXS,
    listStyle: 'none',
    margin: 0,
    padding: 0,
  },
  row: {
    display: 'flex',
    alignItems: 'center',
    gap: tokens.spacingHorizontalS,
    minWidth: 0,
  },
  dirPath: {
    flex: 1,
    minWidth: 0,
    fontFamily: tokens.fontFamilyMonospace,
    wordBreak: 'break-all',
  },
  missing: {
    flex: 1,
    minWidth: 0,
    color: tokens.colorNeutralForeground3,
    '& > *': {
      color: 'inherit',
    },
  },
  pathEntries: {
    listStyle: 'none',
    margin: 0,
    padding: 0,
    fontFamily: tokens.fontFamilyMonospace,
  },
});

function DirPath({ dir }: { dir: ToolSearchDir }) {
  const styles = useStyles();

  if (dir.exists) {
    return <Caption1 className={styles.dirPath}>{dir.path}</Caption1>;
  }
  return (
    <Tooltip content="目录不存在" relationship="description" withArrow>
      {/* Caption1's own text styles override a className, so use its strikethrough prop. */}
      <span className={styles.missing} tabIndex={0}>
        <Caption1 strikethrough className={styles.dirPath}>
          {dir.path}
        </Caption1>
      </span>
    </Tooltip>
  );
}

/** Shows where external tools are looked up; the directory data comes from Go. */
export function ToolSearchDirsHelp() {
  const styles = useStyles();
  const getToolSearchDirs = useConvertSelector((state) => state.getToolSearchDirs);
  const openToolSearchDir = useConvertSelector((state) => state.openToolSearchDir);
  const [dirs, setDirs] = useState<ToolSearchDirs | null>(null);
  const [openError, setOpenError] = useState<string | null>(null);
  const mountedRef = useRef(true);

  const refresh = useCallback(async () => {
    const next = await getToolSearchDirs();
    if (mountedRef.current && next) setDirs(next);
  }, [getToolSearchDirs]);

  useEffect(() => {
    mountedRef.current = true;
    void refresh();
    // A directory may be created while the app is open; re-check when the window regains focus.
    const onFocus = () => void refresh();
    window.addEventListener('focus', onFocus);
    return () => {
      mountedRef.current = false;
      window.removeEventListener('focus', onFocus);
    };
  }, [refresh]);

  const onBrowse = async (dir: string) => {
    setOpenError(null);
    const error = await openToolSearchDir(dir);
    if (!mountedRef.current) return;
    if (error !== null) setOpenError(error);
    void refresh();
  };

  return (
    <div className={styles.root}>
      <Body1 as="p">
        FFmpeg、ADB 等外部工具在路径留空时自动查找：先依次查找下列目录，找不到再查找 PATH 目录。
      </Body1>

      {dirs && (
        <Field
          validationState={openError ? 'error' : 'none'}
          validationMessage={openError ?? undefined}
        >
          <ul className={styles.list} aria-label="查找目录">
            {dirs.extra.map((dir) => (
              <li key={dir.path} className={styles.row}>
                <DirPath dir={dir} />
                <Button
                  icon={<FolderOpenRegular />}
                  disabled={!dir.exists}
                  aria-label={`查看目录 ${dir.path}`}
                  onClick={() => void onBrowse(dir.path)}
                >
                  查看目录
                </Button>
              </li>
            ))}
            <li className={styles.row}>
              <Caption1>PATH 目录</Caption1>
              <InfoTip label="PATH 目录列表">
                <ul className={styles.pathEntries}>
                  {dirs.path.length > 0 ? (
                    dirs.path.map((dir, index) => <li key={`${index}:${dir}`}>{dir}</li>)
                  ) : (
                    <li>（空）</li>
                  )}
                </ul>
              </InfoTip>
            </li>
          </ul>
        </Field>
      )}
    </div>
  );
}
