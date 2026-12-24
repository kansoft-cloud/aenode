import * as React from "react"
import { Eye, EyeOff } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useI18n } from "@/i18n"
import { AsyncCombobox, type AsyncComboboxOption } from "@/shared/components/async-combobox"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { isFullAccess } from "@/shared/lib/permissions"
import { listRoles } from "../settings-api"
import type { RoleItem, UserItem } from "../types"

type PermLevel = "none" | "read" | "operate" | "manage"
const DOMAIN_CONFIG: {
  key: "device" | "zone" | "controller" | "automation" | "system" | "user"
  levels: readonly PermLevel[]
}[] = [
  { key: "device", levels: ["none", "read", "operate", "manage"] },
  { key: "zone", levels: ["none", "read", "manage"] },
  { key: "controller", levels: ["none", "read", "operate", "manage"] },
  { key: "automation", levels: ["none", "read", "operate", "manage"] },
  { key: "system", levels: ["none", "read", "manage"] },
  { key: "user", levels: ["none", "read", "manage"] },
]

interface UserFormSheetProps {
  open: boolean
  onClose: () => void
  editingUser: UserItem | null
  username: string
  setUsername: (v: string) => void
  password: string
  setPassword: (v: string) => void
  displayName: string
  setDisplayName: (v: string) => void
  userRole: AsyncComboboxOption | null
  setUserRole: (v: AsyncComboboxOption | null) => void
  userStatus: string
  setUserStatus: (v: string) => void
  canManage: boolean
  savingUser: boolean
  onSubmit: (e: React.FormEvent) => void
}

export function UserFormSheet({
  open,
  onClose,
  editingUser,
  username,
  setUsername,
  password,
  setPassword,
  displayName,
  setDisplayName,
  userRole,
  setUserRole,
  userStatus,
  setUserStatus,
  canManage,
  savingUser,
  onSubmit,
}: UserFormSheetProps) {
  const { t } = useI18n()
  const isSystemUser = Boolean(editingUser?.is_system)
  const readOnly = !canManage || isSystemUser
  const [visibleForKey, setVisibleForKey] = React.useState<string | null>(null)
  const passwordKey = open ? (editingUser?.id ?? "__new__") : null
  const showPassword = visibleForKey !== null && visibleForKey === passwordKey

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={editingUser ? t.settings.users.edit : t.settings.users.add}
      size="sm"
    >
      <form onSubmit={onSubmit}>
        <FieldGroup>
          <Field>
            <FormFieldLabel required={!readOnly}>{t.session.username}</FormFieldLabel>
            <Input
              value={username}
              onChange={(e) => setUsername(e.target.value.toLowerCase())}
              pattern="^[a-z0-9._-]{3,32}$"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              disabled={readOnly}
              required
            />
          </Field>
          {(!editingUser || !readOnly) && (
            <Field>
              <FormFieldLabel required={!editingUser && !readOnly}>
                {editingUser ? t.settings.users.newPassword : t.settings.users.password}
              </FormFieldLabel>
              <InputGroup>
                <InputGroupInput
                  type={showPassword ? "text" : "password"}
                  minLength={6}
                  autoComplete="new-password"
                  placeholder={editingUser ? t.settings.users.passwordPlaceholder : undefined}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  disabled={readOnly}
                  required={!editingUser}
                />
                <InputGroupAddon align="inline-end">
                  <InputGroupButton
                    type="button"
                    size="icon-xs"
                    onClick={() =>
                      setVisibleForKey((prev) => (prev === passwordKey ? null : passwordKey))
                    }
                    aria-label={showPassword ? t.login.hidePassword : t.login.showPassword}
                  >
                    {showPassword ? <EyeOff /> : <Eye />}
                  </InputGroupButton>
                </InputGroupAddon>
              </InputGroup>
            </Field>
          )}
          <Field>
            <FormFieldLabel required={!readOnly}>{t.settings.users.displayName}</FormFieldLabel>
            <Input
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              disabled={readOnly}
              required
            />
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field>
              <FormFieldLabel required={!readOnly}>{t.session.role}</FormFieldLabel>
              {readOnly ? (
                <Input value={userRole?.name ?? "-"} disabled />
              ) : (
                <AsyncCombobox
                  value={userRole}
                  onChange={setUserRole}
                  fetchPage={(search, cursor, signal) =>
                    listRoles(cursor, undefined, signal, search)
                  }
                  enabled={open}
                  placeholder={t.session.role}
                />
              )}
            </Field>
            <Field>
              <FormFieldLabel required={!readOnly}>{t.settings.users.status}</FormFieldLabel>
              <Select value={userStatus} onValueChange={setUserStatus} disabled={readOnly}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem value="active">{t.settings.users.active}</SelectItem>
                    <SelectItem value="disabled">{t.settings.users.disabled}</SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>
          </div>
          {!readOnly && (
            <div className="flex justify-end">
              <Button type="submit" disabled={savingUser || !userRole?.id}>
                {savingUser && <Spinner data-icon="inline-start" />}
                <span>{t.common.save}</span>
              </Button>
            </div>
          )}
        </FieldGroup>
      </form>
    </ResponsiveSheet>
  )
}

interface RoleFormSheetProps {
  open: boolean
  onClose: () => void
  editingRole: RoleItem | null
  roleName: string
  setRoleName: (v: string) => void
  roleDesc: string
  setRoleDesc: (v: string) => void
  rolePerms: Record<string, string>
  setRolePerms: React.Dispatch<React.SetStateAction<Record<string, string>>>
  prevDomainPermsRef: React.MutableRefObject<Record<string, string>>
  canManage: boolean
  savingRole: boolean
  onSubmit: (e: React.FormEvent) => void
}

export function RoleFormSheet({
  open,
  onClose,
  editingRole,
  roleName,
  setRoleName,
  roleDesc,
  setRoleDesc,
  rolePerms,
  setRolePerms,
  prevDomainPermsRef,
  canManage,
  savingRole,
  onSubmit,
}: RoleFormSheetProps) {
  const { t } = useI18n()
  const isSystemRole = Boolean(editingRole?.is_system)
  const fullAccess = isFullAccess(rolePerms)
  const permsDisabled = !canManage || isSystemRole

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={editingRole ? t.settings.roles.edit : t.settings.roles.add}
      size="md"
    >
      <form onSubmit={onSubmit}>
        <FieldGroup>
          <div className="grid gap-3 sm:grid-cols-2">
            <Field>
              <FormFieldLabel required={!permsDisabled}>{t.settings.roles.name}</FormFieldLabel>
              <Input
                value={roleName}
                onChange={(e) => setRoleName(e.target.value)}
                disabled={permsDisabled}
                required
              />
            </Field>
            <Field>
              <FieldLabel>{t.settings.roles.description}</FieldLabel>
              <Input
                value={roleDesc}
                onChange={(e) => setRoleDesc(e.target.value)}
                disabled={!canManage}
              />
            </Field>
          </div>
          <Separator />
          <div className="flex flex-col gap-2">
            <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {t.settings.roles.permissions}
            </p>
            <div className="flex items-center justify-between gap-3 rounded-lg border bg-muted/30 p-3">
              <div className="flex flex-col gap-0.5">
                <span className="text-sm font-medium">{t.settings.roles.fullAccess}</span>
                <span className="text-xs text-muted-foreground">
                  {t.settings.roles.fullAccessDesc}
                </span>
              </div>
              <Switch
                checked={fullAccess}
                disabled={permsDisabled}
                onCheckedChange={(checked) => {
                  if (checked) {
                    const nonWildcard: Record<string, string> = {}
                    for (const [k, v] of Object.entries(rolePerms)) {
                      if (k !== "*" && v && v !== "none") nonWildcard[k] = v
                    }
                    prevDomainPermsRef.current = nonWildcard
                    setRolePerms({ "*": "*" })
                  } else {
                    setRolePerms({ ...prevDomainPermsRef.current })
                  }
                }}
              />
            </div>
            {!fullAccess && (
              <div className="flex flex-col gap-2">
                {DOMAIN_CONFIG.map(({ key: domain, levels }) => {
                  const current = rolePerms[domain] ?? "none"
                  return (
                    <div
                      key={domain}
                      className="flex flex-col gap-2 rounded-lg border p-3 sm:flex-row sm:items-center sm:justify-between"
                    >
                      <span className="text-sm font-medium">
                        {t.settings.roles.domains[domain]}
                      </span>
                      <ToggleGroup
                        type="single"
                        size="sm"
                        variant="outline"
                        disabled={permsDisabled}
                        value={current}
                        onValueChange={(lvl) => {
                          if (lvl) setRolePerms((prev) => ({ ...prev, [domain]: lvl }))
                        }}
                      >
                        {levels.map((lvl) => (
                          <ToggleGroupItem key={lvl} value={lvl}>
                            {t.settings.roles.levels[lvl]}
                          </ToggleGroupItem>
                        ))}
                      </ToggleGroup>
                    </div>
                  )
                })}
              </div>
            )}
          </div>
          {canManage && (
            <div className="flex justify-end">
              <Button type="submit" disabled={savingRole}>
                {savingRole && <Spinner data-icon="inline-start" />}
                <span>{t.common.save}</span>
              </Button>
            </div>
          )}
        </FieldGroup>
      </form>
    </ResponsiveSheet>
  )
}

export function UserRoleDeleteSheets({
  deleteUserTarget,
  onCloseDeleteUser,
  onConfirmDeleteUser,
  deleteRoleTarget,
  onCloseDeleteRole,
  onConfirmDeleteRole,
}: {
  deleteUserTarget: UserItem | null
  onCloseDeleteUser: () => void
  onConfirmDeleteUser: () => void
  deleteRoleTarget: RoleItem | null
  onCloseDeleteRole: () => void
  onConfirmDeleteRole: () => void
}) {
  const { t } = useI18n()
  return (
    <>
      <ConfirmSheet
        open={deleteUserTarget !== null}
        onClose={onCloseDeleteUser}
        onConfirm={onConfirmDeleteUser}
        title={t.common.delete}
        description={t.settings.users.deleteConfirm}
      />
      <ConfirmSheet
        open={deleteRoleTarget !== null}
        onClose={onCloseDeleteRole}
        onConfirm={onConfirmDeleteRole}
        title={t.common.delete}
        description={t.settings.roles.deleteConfirm}
      />
    </>
  )
}
