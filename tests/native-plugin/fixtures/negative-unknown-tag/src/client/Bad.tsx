/** Tag outside the IR v0 whitelist: must fail with file:line. */
export function Bad({ t }: { t: (key: string) => string }) {
  return <marquee>{t('title')}</marquee>
}
