import { Field, Option, Switch, makeStyles } from '@fluentui/react-components';
import { Dropdown } from '@/components/Dropdown';
import { DropdownOptionLabel } from '@/components/DropdownOptionLabel';
import { InfoTip } from '@/components/InfoTip';
import { useSetting } from '@/hooks/useConvertStore';
import { useOptimisticSetting } from '@/hooks/useOptimisticSetting';
import { AAC_ENCODERS, OGG_ENCODERS } from '@/settings/labels';
import { AACEncoder, OGGEncoder } from '~protocol';
import { FFmpegField } from './FFmpegField';
import { SettingsSection } from './SettingsSection';

const useStyles = makeStyles({
  vbrRow: {
    display: 'flex',
    alignItems: 'center',
  },
});

export function FFmpegSettingsSection() {
  const styles = useStyles();
  const aacEncoder = useOptimisticSetting(
    useSetting((settings) => settings.ffmpeg.aacEncoder),
    (value) => ({ ffmpeg: { aacEncoder: value } }),
  );
  const aacWithVBR = useOptimisticSetting(
    useSetting((settings) => settings.ffmpeg.aacWithVBR),
    (value) => ({ ffmpeg: { aacWithVBR: value } }),
  );
  const oggEncoder = useOptimisticSetting(
    useSetting((settings) => settings.ffmpeg.oggEncoder),
    (value) => ({ ffmpeg: { oggEncoder: value } }),
  );

  return (
    <SettingsSection id="ffmpeg">
      <FFmpegField />

      <Field label="AAC 编码器">
        <Dropdown
          value={aacEncoder.value}
          onOptionSelect={(_, data) => {
            if (!data.optionValue) return;
            void aacEncoder.commit(data.optionValue as AACEncoder);
          }}
        >
          {AAC_ENCODERS.map((item) => (
            <Option key={item.value} value={item.value} text={item.text}>
              <DropdownOptionLabel text={item.text} hint={item.hint} />
            </Option>
          ))}
        </Dropdown>
      </Field>

      <div className={styles.vbrRow}>
        <Switch
          label="AAC: 使用动态码率 (VBR)"
          checked={aacWithVBR.value}
          onChange={(_, data) => void aacWithVBR.commit(Boolean(data.checked))}
        />
        <InfoTip label="动态码率 (VBR) 说明">
          该设置对 FFmpeg 实现的 aac 编码器无效，仅在使用 aac_at 或 libfdk_aac 时生效。
        </InfoTip>
      </div>

      <Field label="OGG 编码器" hint="注意：苹果设备原生不支持 ogg 格式，需使用第三方播放器。">
        <Dropdown
          value={oggEncoder.value}
          onOptionSelect={(_, data) => {
            if (!data.optionValue) return;
            void oggEncoder.commit(data.optionValue as OGGEncoder);
          }}
        >
          {OGG_ENCODERS.map((item) => (
            <Option key={item.value} value={item.value} text={item.text}>
              <DropdownOptionLabel text={item.text} hint={item.hint} />
            </Option>
          ))}
        </Dropdown>
      </Field>
    </SettingsSection>
  );
}
