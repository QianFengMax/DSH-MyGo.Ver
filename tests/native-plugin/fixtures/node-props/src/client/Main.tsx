import type { ReactNode } from 'react'
import { SettingsValueField } from '@deepseek-ai/dsh-client-ui-primitives'

type Translate = (key: string) => string

export function Main({ t }: { t: Translate }): ReactNode {
  return (
    <SettingsValueField
      id="node-props-demo"
      label={t('label')}
      text=""
      overridden={false}
      invalid={false}
      overriddenLabel="override"
      resetLabel="reset"
      invalidLabel="invalid"
      disabled={false}
      onEdit={() => {}}
      onReset={() => {}}
      help={{ label: t('help'), content: <span>{t('helpBody')}</span> }}
    />
  )
}
