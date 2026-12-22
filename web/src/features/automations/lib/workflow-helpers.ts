import type * as React from "react"
import { MouseSensor, TouchSensor, useSensor, useSensors } from "@dnd-kit/core"
import type { useI18n } from "@/i18n"
import type { AutomationTriggerItem, FlowStepItem } from "../types"

type Translations = ReturnType<typeof useI18n>["t"]

export interface ValidationFocus {
  targetKey: string
  expandIfIds: string[]
  nonce: number
}

export interface ValidationErrorResult {
  kind:
    | "name"
    | "triggers_empty"
    | "trigger"
    | "step"
    | "branch_conditions_empty"
    | "condition"
  targetKey: string
  expandIfIds: string[]
  message: string
}

export function newLocalId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID()
  }
  return `id-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`
}

function isInteractiveTarget(target: EventTarget | null): boolean {
  return (
    target instanceof Element &&
    Boolean(
      target.closest(
        'button, input, select, textarea, [role="combobox"], [data-no-drag]'
      )
    )
  )
}

export class SmartMouseSensor extends MouseSensor {
  static activators = [
    {
      eventName: "onMouseDown" as const,
      handler: ({ nativeEvent }: React.MouseEvent) =>
        nativeEvent.button === 0 && !isInteractiveTarget(nativeEvent.target),
    },
  ]
}

export class SmartTouchSensor extends TouchSensor {
  static activators = [
    {
      eventName: "onTouchStart" as const,
      handler: ({ nativeEvent }: React.TouchEvent) =>
        !isInteractiveTarget(nativeEvent.target),
    },
  ]
}

export function useWorkflowDndSensors() {
  return useSensors(
    useSensor(SmartMouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(SmartTouchSensor, {
      activationConstraint: { delay: 200, tolerance: 8 },
    })
  )
}

export function isDialogEnterSafe(e: React.KeyboardEvent): boolean {
  if (
    e.key !== "Enter" ||
    e.shiftKey ||
    e.metaKey ||
    e.ctrlKey ||
    e.altKey ||
    e.nativeEvent.isComposing
  ) {
    return false
  }
  const target = e.target
  if (!(target instanceof HTMLElement)) return false
  if (target.getAttribute("aria-expanded") === "true") return false
  if (
    target.closest(
      '[role="combobox"], [role="listbox"], [data-slot="combobox-content"], [data-slot="select-content"], textarea, button'
    )
  ) {
    return false
  }
  return true
}

export function isScheduleIncomplete(t: AutomationTriggerItem): boolean {
  const spec =
    t.schedule ??
    (t.value && typeof t.value === "object"
      ? (t.value as AutomationTriggerItem["schedule"])
      : undefined)
  if (!spec?.mode) return true
  if (spec.mode === "cron") return !spec.time
  if (spec.mode === "interval") return !spec.interval_sec || spec.interval_sec <= 0
  if (spec.mode === "once") return !spec.at
  return true
}

function findFirstStepError(
  steps: FlowStepItem[],
  triggerIds: Set<string>,
  ancestorIfIds: string[],
  t: Translations
): ValidationErrorResult | null {
  const { workflows } = t.automations
  for (const s of steps) {
    const stepTypeLabel =
      s.type && s.type in workflows.stepTypes
        ? workflows.stepTypes[s.type as keyof typeof workflows.stepTypes]
        : workflows.addStep

    if (!s.type) {
      return {
        kind: "step",
        targetKey: `step-${s.id}`,
        expandIfIds: ancestorIfIds,
        message: workflows.validation.incompleteStep.replace("{{type}}", stepTypeLabel),
      }
    }

    if (
      (s.type === "device_control" ||
        s.type === "iopoint_write" ||
        s.type === "run_scene" ||
        s.type === "stop_scene") &&
      !s.target_id
    ) {
      return {
        kind: "step",
        targetKey: `step-${s.id}`,
        expandIfIds: ancestorIfIds,
        message: workflows.validation.incompleteStep.replace("{{type}}", stepTypeLabel),
      }
    }

    if (s.type === "wait_for_condition") {
      const invalidWait =
        !s.conditions ||
        s.conditions.length === 0 ||
        s.conditions.some(
          (c) =>
            !c.type ||
            ((c.type === "device" || c.type === "io_point") && !c.target_id) ||
            (c.type === "time_range" && (!c.start_time || !c.end_time))
        )
      if (invalidWait) {
        return {
          kind: "step",
          targetKey: `step-${s.id}`,
          expandIfIds: ancestorIfIds,
          message: workflows.validation.incompleteStep.replace("{{type}}", stepTypeLabel),
        }
      }
    }

    if (s.type === "if") {
      const nextAncestors = [...ancestorIfIds, s.id]
      if (!s.branches || s.branches.length === 0) {
        return {
          kind: "step",
          targetKey: `step-${s.id}`,
          expandIfIds: ancestorIfIds,
          message: workflows.validation.incompleteStep.replace("{{type}}", stepTypeLabel),
        }
      }

      for (let bIdx = 0; bIdx < s.branches.length; bIdx++) {
        const br = s.branches[bIdx]
        const branchLabel = bIdx === 0 ? workflows.ifBranch : workflows.elseIfBranch

        if (!br.conditions || br.conditions.length === 0) {
          return {
            kind: "branch_conditions_empty",
            targetKey: `branch-${br.id}`,
            expandIfIds: nextAncestors,
            message: workflows.validation.emptyBranchConditions.replace(
              "{{branch}}",
              branchLabel
            ),
          }
        }

        for (let cIdx = 0; cIdx < br.conditions.length; cIdx++) {
          const c = br.conditions[cIdx]
          if (c.type === "trigger" && (!c.target_id || !triggerIds.has(c.target_id))) {
            return {
              kind: "condition",
              targetKey: `cond-${br.id}-${cIdx}`,
              expandIfIds: nextAncestors,
              message: workflows.validation.missingTriggerCondition.replace(
                "{{branch}}",
                branchLabel
              ),
            }
          }
          if (
            !c.type ||
            ((c.type === "device" || c.type === "io_point") && !c.target_id) ||
            (c.type === "time_range" && (!c.start_time || !c.end_time))
          ) {
            return {
              kind: "condition",
              targetKey: `cond-${br.id}-${cIdx}`,
              expandIfIds: nextAncestors,
              message: workflows.validation.incompleteCondition.replace(
                "{{branch}}",
                branchLabel
              ),
            }
          }
        }

        const nestedErr = findFirstStepError(br.steps, triggerIds, nextAncestors, t)
        if (nestedErr) return nestedErr
      }

      if (s.else_steps) {
        const elseErr = findFirstStepError(s.else_steps, triggerIds, nextAncestors, t)
        if (elseErr) return elseErr
      }
    }
  }
  return null
}

export function findFirstAutomationError({
  name,
  triggers,
  steps,
  t,
}: {
  name: string
  triggers: AutomationTriggerItem[]
  steps: FlowStepItem[]
  t: Translations
}): ValidationErrorResult | null {
  const { workflows } = t.automations
  if (!name.trim()) {
    return {
      kind: "name",
      targetKey: "automation-name",
      expandIfIds: [],
      message: workflows.validation.missingName,
    }
  }

  if (triggers.length === 0) {
    return {
      kind: "triggers_empty",
      targetKey: "triggers-section",
      expandIfIds: [],
      message: workflows.validation.emptyTriggers,
    }
  }

  for (let i = 0; i < triggers.length; i++) {
    const tr = triggers[i]
    const incomplete =
      !tr.type ||
      ((tr.type === "device" || tr.type === "io_point") && !tr.target_id) ||
      (tr.type === "schedule" && isScheduleIncomplete(tr))
    if (incomplete) {
      const trName =
        tr.name?.trim() || workflows.triggerDefaultName.replace("{{n}}", String(i + 1))
      return {
        kind: "trigger",
        targetKey: `trigger-${tr.id}`,
        expandIfIds: [],
        message: workflows.validation.incompleteTrigger.replace("{{name}}", trName),
      }
    }
  }

  const triggerIds = new Set(triggers.map((tr) => tr.id))
  return findFirstStepError(steps, triggerIds, [], t)
}
