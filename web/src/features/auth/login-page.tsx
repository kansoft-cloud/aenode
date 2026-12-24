import * as React from "react"
import { Eye, EyeOff } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Field, FieldGroup } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { TopControls } from "@/shared/components/top-controls"
import { withBasePath } from "@/shared/lib/base-path"
import { useAuth } from "./auth-context"

export function LoginPage() {
  const { t, tError } = useI18n()
  const { signIn } = useAuth()
  const [username, setUsername] = React.useState("")
  const [password, setPassword] = React.useState("")
  const [showPassword, setShowPassword] = React.useState(false)
  const [isSubmitting, setIsSubmitting] = React.useState(false)

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (isSubmitting) return

    const trimmedUser = username.trim()
    if (!trimmedUser || !password) {
      toast.error(t.errors.requiredFields)
      return
    }

    setIsSubmitting(true)

    try {
      await signIn(trimmedUser, password)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <div className="relative flex min-h-dvh flex-col bg-background px-4 pt-[calc(1.5rem+env(safe-area-inset-top))] pb-[calc(1.5rem+env(safe-area-inset-bottom))]">
      <header className="flex justify-end">
        <TopControls />
      </header>

      <main className="flex flex-1 items-center justify-center py-6">
        <Card className="w-full max-w-sm">
          <CardHeader className="items-center text-center">
            <img
              src={withBasePath("/pwa-192x192.png")}
              alt=""
              className="mx-auto mb-1 size-12 object-contain"
            />
            <CardTitle>{t.appName}</CardTitle>
            <CardDescription>{t.login.subtitle}</CardDescription>
          </CardHeader>

          <CardContent className="flex flex-col gap-4">
            <form onSubmit={handleSubmit} noValidate>
              <FieldGroup>
                <Field>
                  <FormFieldLabel htmlFor="username" required>
                    {t.login.usernameLabel}
                  </FormFieldLabel>
                  <Input
                    id="username"
                    name="username"
                    type="text"
                    value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    placeholder={t.login.usernamePlaceholder}
                    autoComplete="username"
                    autoCapitalize="none"
                    autoCorrect="off"
                    spellCheck={false}
                    autoFocus
                    disabled={isSubmitting}
                  />
                </Field>

                <Field>
                  <FormFieldLabel htmlFor="password" required>
                    {t.login.passwordLabel}
                  </FormFieldLabel>
                  <InputGroup>
                    <InputGroupInput
                      id="password"
                      name="password"
                      type={showPassword ? "text" : "password"}
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      placeholder={t.login.passwordPlaceholder}
                      autoComplete="current-password"
                      disabled={isSubmitting}
                    />
                    <InputGroupAddon align="inline-end">
                      <InputGroupButton
                        type="button"
                        size="icon-xs"
                        onClick={() => setShowPassword((prev) => !prev)}
                        aria-label={
                          showPassword
                            ? t.login.hidePassword
                            : t.login.showPassword
                        }
                        disabled={isSubmitting}
                      >
                        {showPassword ? <EyeOff /> : <Eye />}
                      </InputGroupButton>
                    </InputGroupAddon>
                  </InputGroup>
                </Field>

                <Button
                  type="submit"
                  size="lg"
                  disabled={isSubmitting}
                  className="w-full"
                >
                  {isSubmitting ? (
                    <>
                      <Spinner data-icon="inline-start" />
                      <span>{t.login.submitting}</span>
                    </>
                  ) : (
                    <span>{t.login.submit}</span>
                  )}
                </Button>
              </FieldGroup>
            </form>
          </CardContent>
        </Card>
      </main>
    </div>
  )
}
