import * as React from "react"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { useI18n } from "@/i18n"

interface DelayDurationInputProps {
  durationSec: number
  onChange: (nextSec: number) => void
}

export function DelayDurationInput({ durationSec, onChange }: DelayDurationInputProps) {
  const { t } = useI18n()
  const [draft, setDraft] = React.useState(() => String(durationSec))

  return (
    <InputGroup className="w-full @md:w-32">
      <InputGroupInput
        type="text"
        inputMode="decimal"
        aria-label={t.automations.rules.durationSec}
        placeholder={t.automations.rules.durationSec}
        value={draft}
        onChange={(e) => {
          const raw = e.target.value
          if (!/^\d*[.,]?\d{0,3}$/.test(raw)) return
          setDraft(raw)
          const num = Number(raw.replace(",", "."))
          if (raw !== "" && Number.isFinite(num) && num >= 0.001) {
            onChange(Math.round(num * 1000) / 1000)
          }
        }}
        onBlur={() => setDraft(String(durationSec))}
      />
      <InputGroupAddon align="inline-end">
        {t.automations.rules.secondsShort}
      </InputGroupAddon>
    </InputGroup>
  )
}
