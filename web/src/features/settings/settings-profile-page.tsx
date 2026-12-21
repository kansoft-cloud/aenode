import * as React from "react"
import { Eye, EyeOff, KeyRound, Save } from "lucide-react"
import { toast } from "sonner"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import {
  changePasswordRequest,
  updateProfileRequest,
} from "@/features/auth/auth-api"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"

export function SettingsProfilePage() {
  const { t, tError } = useI18n()
  const { user, updateUser } = useAuth()

  const [displayNameDraft, setDisplayNameDraft] = React.useState<string | null>(
    null
  )
  const displayName = displayNameDraft ?? user?.display_name ?? ""
  const [savingProfile, setSavingProfile] = React.useState(false)

  const [passwordSheetOpen, setPasswordSheetOpen] = React.useState(false)
  const [oldPassword, setOldPassword] = React.useState("")
  const [newPassword, setNewPassword] = React.useState("")
  const [confirmPassword, setConfirmPassword] = React.useState("")
  const [showOldPassword, setShowOldPassword] = React.useState(false)
  const [showNewPassword, setShowNewPassword] = React.useState(false)
  const [showConfirmPassword, setShowConfirmPassword] = React.useState(false)
  const [changingPassword, setChangingPassword] = React.useState(false)

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!displayName.trim()) return
    setSavingProfile(true)
    try {
      const updated = await updateProfileRequest(displayName.trim())
      updateUser(updated)
      setDisplayNameDraft(null)
      toast.success(t.settings.profile.saved)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingProfile(false)
    }
  }

  const openPasswordSheet = () => {
    setOldPassword("")
    setNewPassword("")
    setConfirmPassword("")
    setShowOldPassword(false)
    setShowNewPassword(false)
    setShowConfirmPassword(false)
    setPasswordSheetOpen(true)
  }

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault()
    if (newPassword !== confirmPassword) {
      toast.error(t.settings.profile.passwordMismatch)
      return
    }
    setChangingPassword(true)
    try {
      await changePasswordRequest(oldPassword, newPassword)
      setPasswordSheetOpen(false)
      toast.success(t.settings.profile.passwordChanged)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setChangingPassword(false)
    }
  }

  const avatarInitial = (user?.display_name || user?.username || "U")
    .slice(0, 1)
    .toUpperCase()

  return (
    <div className="flex flex-col gap-5">
      <div className="flex items-center gap-3">
        <Avatar size="lg">
          <AvatarFallback className="bg-primary/20 font-semibold text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
            {avatarInitial}
          </AvatarFallback>
        </Avatar>
        <div className="min-w-0">
          <h2 className="truncate text-lg font-semibold tracking-tight">
            {user?.display_name || user?.username || t.settings.tabs.account}
          </h2>
          <p className="truncate text-sm text-muted-foreground">
            @{user?.username ?? "-"} · {user?.role?.name ?? "-"}
          </p>
        </div>
      </div>

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="space-y-1">
          <h3 className="text-sm font-medium">{t.settings.profile.infoTitle}</h3>
          <p className="text-sm text-muted-foreground">
            {t.settings.profile.infoDesc}
          </p>
        </div>

        <form
          onSubmit={(e) => void handleSaveProfile(e)}
          className="min-w-0 max-w-lg"
        >
          <FieldGroup>
            <Field>
              <FormFieldLabel htmlFor="profile-display-name" required>
                {t.settings.users.displayName}
              </FormFieldLabel>
              <Input
                id="profile-display-name"
                value={displayName}
                onChange={(e) => setDisplayNameDraft(e.target.value)}
                required
              />
            </Field>

            <div className="flex justify-end">
              <Button
                type="submit"
                disabled={savingProfile || !displayName.trim()}
              >
                {savingProfile ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <Save data-icon="inline-start" />
                )}
                <span>{t.settings.profile.save}</span>
              </Button>
            </div>
          </FieldGroup>
        </form>
      </section>

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="space-y-1">
          <h3 className="text-sm font-medium">
            {t.settings.profile.passwordTitle}
          </h3>
          <p className="text-sm text-muted-foreground">
            {t.settings.profile.passwordDesc}
          </p>
        </div>

        <div className="flex min-w-0 max-w-lg justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={openPasswordSheet}
          >
            <KeyRound data-icon="inline-start" />
            <span>{t.settings.profile.passwordTitle}</span>
          </Button>
        </div>
      </section>

      <ResponsiveSheet
        open={passwordSheetOpen}
        onClose={() => setPasswordSheetOpen(false)}
        title={t.settings.profile.passwordTitle}
        description={t.settings.profile.passwordDesc}
        size="sm"
      >
        <form onSubmit={(e) => void handleChangePassword(e)}>
          <FieldGroup>
            <Field>
              <FormFieldLabel htmlFor="profile-old-password" required>
                {t.settings.profile.oldPassword}
              </FormFieldLabel>
              <InputGroup>
                <InputGroupInput
                  id="profile-old-password"
                  type={showOldPassword ? "text" : "password"}
                  value={oldPassword}
                  onChange={(e) => setOldPassword(e.target.value)}
                  required
                />
                <InputGroupAddon align="inline-end">
                  <InputGroupButton
                    type="button"
                    size="icon-xs"
                    onClick={() => setShowOldPassword((prev) => !prev)}
                    aria-label={
                      showOldPassword
                        ? t.login.hidePassword
                        : t.login.showPassword
                    }
                  >
                    {showOldPassword ? <EyeOff /> : <Eye />}
                  </InputGroupButton>
                </InputGroupAddon>
              </InputGroup>
            </Field>

            <Field>
              <FormFieldLabel htmlFor="profile-new-password" required>
                {t.settings.profile.newPassword}
              </FormFieldLabel>
              <InputGroup>
                <InputGroupInput
                  id="profile-new-password"
                  type={showNewPassword ? "text" : "password"}
                  minLength={6}
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  required
                />
                <InputGroupAddon align="inline-end">
                  <InputGroupButton
                    type="button"
                    size="icon-xs"
                    onClick={() => setShowNewPassword((prev) => !prev)}
                    aria-label={
                      showNewPassword
                        ? t.login.hidePassword
                        : t.login.showPassword
                    }
                  >
                    {showNewPassword ? <EyeOff /> : <Eye />}
                  </InputGroupButton>
                </InputGroupAddon>
              </InputGroup>
            </Field>

            <Field>
              <FormFieldLabel htmlFor="profile-confirm-password" required>
                {t.settings.profile.confirmPassword}
              </FormFieldLabel>
              <InputGroup>
                <InputGroupInput
                  id="profile-confirm-password"
                  type={showConfirmPassword ? "text" : "password"}
                  minLength={6}
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  required
                />
                <InputGroupAddon align="inline-end">
                  <InputGroupButton
                    type="button"
                    size="icon-xs"
                    onClick={() => setShowConfirmPassword((prev) => !prev)}
                    aria-label={
                      showConfirmPassword
                        ? t.login.hidePassword
                        : t.login.showPassword
                    }
                  >
                    {showConfirmPassword ? <EyeOff /> : <Eye />}
                  </InputGroupButton>
                </InputGroupAddon>
              </InputGroup>
            </Field>

            <div className="flex justify-end">
              <Button type="submit" disabled={changingPassword}>
                {changingPassword && <Spinner data-icon="inline-start" />}
                <span>{t.settings.profile.changePassword}</span>
              </Button>
            </div>
          </FieldGroup>
        </form>
      </ResponsiveSheet>
    </div>
  )
}
