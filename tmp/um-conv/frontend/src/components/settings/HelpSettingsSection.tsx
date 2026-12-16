import { Subtitle2, makeStyles, tokens } from '@fluentui/react-components';
import { SettingsSection } from './SettingsSection';
import { ToolSearchDirsHelp } from './ToolSearchDirsHelp';

const useStyles = makeStyles({
  subtitle: {
    margin: 0,
    marginTop: tokens.spacingVerticalS,
  },
});

export function HelpSettingsSection() {
  const styles = useStyles();

  return (
    <SettingsSection id="help">
      <Subtitle2 as="h3" className={styles.subtitle}>
        外部工具
      </Subtitle2>
      <ToolSearchDirsHelp />
    </SettingsSection>
  );
}
