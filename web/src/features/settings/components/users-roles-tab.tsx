import * as React from "react"
import { Plus, Search, Shield, Trash2, Users } from "lucide-react"
import { toast } from "sonner"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import type { AsyncComboboxOption } from "@/shared/components/async-combobox"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { StatusBadge } from "@/shared/components/status-badge"
import { useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { hasPermission, isFullAccess } from "@/shared/lib/permissions"
import { createRole, createUser, deleteRole, deleteUser, listRoles, listUsers, resetUserPassword, updateRole, updateUser } from "../settings-api"
import type { RoleItem, UserItem } from "../types"
import { RoleFormSheet, UserFormSheet, UserRoleDeleteSheets } from "./users-roles-sheets"

const USERNAME_PATTERN = /^[a-z0-9._-]{3,32}$/

export function UsersRolesTab({ section }: { section?: "users" | "roles" }) {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManageUsers = hasPermission(user?.role?.permissions, "user", "manage")
  const showUsers = !section || section === "users"
  const showRoles = !section || section === "roles"
  const [userSearch, setUserSearch] = React.useState("")
  const [roleSearch, setRoleSearch] = React.useState("")
  const debouncedUserSearch = useDebouncedValue(userSearch, 300)
  const debouncedRoleSearch = useDebouncedValue(roleSearch, 300)

  const [userSheetOpen, setUserSheetOpen] = React.useState(false)
  const [editingUser, setEditingUser] = React.useState<UserItem | null>(null)
  const [username, setUsername] = React.useState("")
  const [password, setPassword] = React.useState("")
  const [displayName, setDisplayName] = React.useState("")
  const [userRole, setUserRole] = React.useState<AsyncComboboxOption | null>(null)
  const [userStatus, setUserStatus] = React.useState("active")
  const [savingUser, setSavingUser] = React.useState(false)
  const [deleteUserTarget, setDeleteUserTarget] = React.useState<UserItem | null>(null)

  const [roleSheetOpen, setRoleSheetOpen] = React.useState(false)
  const [editingRole, setEditingRole] = React.useState<RoleItem | null>(null)
  const [roleName, setRoleName] = React.useState("")
  const [roleDesc, setRoleDesc] = React.useState("")
  const [rolePerms, setRolePerms] = React.useState<Record<string, string>>({})
  const prevDomainPermsRef = React.useRef<Record<string, string>>({ device: "read", zone: "read" })
  const [savingRole, setSavingRole] = React.useState(false)
  const [deleteRoleTarget, setDeleteRoleTarget] = React.useState<RoleItem | null>(null)

  const {
    items: users,
    setItems: setUsers,
    loading: loadingUsers,
    loadingMore: loadingMoreUsers,
    hasMore: hasMoreUsers,
    loadMore: loadMoreUsers,
    reload: reloadUsers,
  } = useCursorList(
    (cursor, signal) => listUsers(cursor, undefined, signal, debouncedUserSearch),
    [debouncedUserSearch],
    showUsers
  )

  const {
    items: roles,
    setItems: setRoles,
    loading: loadingRoles,
    loadingMore: loadingMoreRoles,
    hasMore: hasMoreRoles,
    loadMore: loadMoreRoles,
  } = useCursorList(
    (cursor, signal) => listRoles(cursor, undefined, signal, debouncedRoleSearch),
    [debouncedRoleSearch],
    showRoles
  )

  const loading = (showUsers && loadingUsers) || (showRoles && loadingRoles)

  const openUserSheet = (u?: UserItem) => {
    setUserSheetOpen(true)
    if (u) {
      setEditingUser(u)
      setUsername(u.username)
      setPassword("")
      setDisplayName(u.display_name)
      const roleMatch = u.role ?? roles.find((r) => r.id === u.role_id)
      setUserRole(
        roleMatch
          ? { id: roleMatch.id, name: roleMatch.name }
          : u.role_id
            ? { id: u.role_id, name: u.role_id }
            : null
      )
      setUserStatus(u.status)
    } else {
      setEditingUser(null)
      setUsername("")
      setPassword("")
      setDisplayName("")
      setUserRole(roles[0] ? { id: roles[0].id, name: roles[0].name } : null)
      setUserStatus("active")
    }
  }

  const handleSaveUser = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!userRole?.id) return
    const normalizedUsername = username.trim().toLowerCase()
    if (!USERNAME_PATTERN.test(normalizedUsername)) {
      toast.error(t.errors.invalid_username)
      return
    }
    if (editingUser?.is_system) return
    if ((!editingUser && password.length < 6) || (editingUser && password.length > 0 && password.length < 6)) {
      toast.error(t.errors.invalid_password)
      return
    }
    const trimmedDisplayName = displayName.trim()
    const profileChanged = editingUser
      ? normalizedUsername !== editingUser.username ||
        trimmedDisplayName !== editingUser.display_name ||
        userRole.id !== editingUser.role_id ||
        userStatus !== editingUser.status
      : true
    const passwordChanged = password.length > 0
    if (editingUser && !profileChanged && !passwordChanged) {
      setUserSheetOpen(false)
      return
    }
    setSavingUser(true)
    try {
      if (editingUser) {
        if (profileChanged) {
          const updated = await updateUser(editingUser.id, {
            username: normalizedUsername,
            display_name: trimmedDisplayName,
            role_id: userRole.id,
            status: userStatus,
          })
          setUsers((prev) => prev.map((u) => (u.id === updated.id ? updated : u)))
          setEditingUser(updated)
        }
        if (passwordChanged) {
          await resetUserPassword(editingUser.id, password)
          toast.success(t.settings.profile.passwordChanged)
        }
      } else {
        const created = await createUser({
          username: normalizedUsername,
          password,
          display_name: trimmedDisplayName,
          role_id: userRole.id,
          status: userStatus,
        })
        setUsers((prev) => [created, ...prev])
      }
      setPassword("")
      setUserSheetOpen(false)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingUser(false)
    }
  }

  const openRoleSheet = (r?: RoleItem) => {
    setRoleSheetOpen(true)
    if (r) {
      setEditingRole(r)
      setRoleName(r.name)
      setRoleDesc(r.description ?? "")
      const perms = { ...r.permissions }
      const full = isFullAccess(perms)
      prevDomainPermsRef.current = full ? { device: "read", zone: "read" } : perms
      setRolePerms(full ? { "*": "*" } : perms)
    } else {
      setEditingRole(null)
      setRoleName("")
      setRoleDesc("")
      const def = { device: "read", zone: "read" }
      prevDomainPermsRef.current = def
      setRolePerms(def)
    }
  }

  const handleSaveRole = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!roleName.trim()) return
    setSavingRole(true)
    try {
      const cleanPerms: Record<string, string> = {}
      if (isFullAccess(rolePerms)) {
        cleanPerms["*"] = "*"
      } else {
        for (const [k, v] of Object.entries(rolePerms)) {
          if (k !== "*" && v && v !== "none") cleanPerms[k] = v
        }
      }
      const payload = {
        name: roleName.trim(),
        description: roleDesc.trim() || null,
        permissions: cleanPerms,
      }
      if (editingRole) {
        const updated = await updateRole(editingRole.id, payload)
        setRoles((prev) => prev.map((r) => (r.id === updated.id ? updated : r)))
        setUsers((prev) =>
          prev.map((u) => (u.role_id === updated.id ? { ...u, role: updated } : u))
        )
      } else {
        const created = await createRole(payload)
        setRoles((prev) => [created, ...prev])
      }
      setRoleSheetOpen(false)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingRole(false)
    }
  }

  if (loading) {
    return (
      <div className="flex flex-col gap-6">
        {showUsers && <CardGridSkeleton minWidth={240} count={3} compact />}
        {showRoles && <CardGridSkeleton minWidth={240} count={3} compact />}
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-6">
      {showUsers && (
      <section className="flex flex-col gap-3">
        {!section && (
          <div className="flex items-center gap-2">
            <Users className="size-4 text-muted-foreground" />
            <h2 className="text-sm font-semibold">{t.settings.users.title}</h2>
          </div>
        )}
        <div className="flex flex-wrap items-center justify-between gap-2">
          <InputGroup className="min-w-[200px] flex-1 sm:max-w-xs">
            <InputGroupAddon>
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              value={userSearch}
              onChange={(e) => setUserSearch(e.target.value)}
              placeholder={t.common.search}
            />
          </InputGroup>
          {canManageUsers && (
            <Button type="button" className="ml-auto" onClick={() => openUserSheet()}>
              <Plus data-icon="inline-start" />
              <span>{t.settings.users.add}</span>
            </Button>
          )}
        </div>

        {users.length === 0 ? (
          <EmptyState icon={Search} title={t.common.noSearchResults} />
        ) : (
        <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,260px),1fr))] gap-3">
          {users.map((u) => {
            const isActive = u.status === "active"
            const initial = (u.display_name || u.username || "U")
              .slice(0, 1)
              .toUpperCase()
            return (
              <Card
                key={u.id}
                size="sm"
                onClick={() => openUserSheet(u)}
                className={`cursor-pointer justify-between transition-colors hover:bg-muted/30 ${
                  !isActive ? "opacity-75" : ""
                }`}
              >
                <CardHeader>
                  <div className="flex min-w-0 items-start justify-between gap-2">
                    <div className="flex min-w-0 items-center gap-3">
                      <Avatar size="lg">
                        <AvatarFallback className="font-semibold">
                          {initial}
                        </AvatarFallback>
                      </Avatar>
                      <div className="min-w-0 flex-1">
                        <CardTitle className="truncate">
                          {u.display_name || u.username}
                        </CardTitle>
                        <CardDescription className="truncate">
                          @{u.username}
                        </CardDescription>
                      </div>
                    </div>
                    <span
                      title={
                        isActive
                          ? t.settings.users.active
                          : t.settings.users.disabled
                      }
                      aria-label={
                        isActive
                          ? t.settings.users.active
                          : t.settings.users.disabled
                      }
                      className={`mt-1 size-2.5 shrink-0 rounded-full ${
                        isActive ? "bg-primary" : "bg-muted-foreground/40"
                      }`}
                    />
                  </div>
                </CardHeader>

                <CardContent className="flex items-center justify-between gap-2">
                  <Badge variant="outline" className="max-w-full truncate font-normal">
                    {u.role?.name ?? "-"}
                  </Badge>
                  {!u.is_system && canManageUsers && (
                    <Button
                      type="button"
                      size="icon-sm"
                      variant="destructive"
                      aria-label={t.common.delete}
                      className="shrink-0"
                      onClick={(e) => {
                        e.stopPropagation()
                        setDeleteUserTarget(u)
                      }}
                    >
                      <Trash2 />
                    </Button>
                  )}
                </CardContent>
              </Card>
            )
          })}
        </div>
        )}
        <InfiniteScrollSentinel
          hasMore={hasMoreUsers}
          loadingMore={loadingMoreUsers}
          variant="card"
          onLoadMore={() => void loadMoreUsers()}
        />
      </section>
      )}

      {showRoles && (
      <section className="flex flex-col gap-3">
        {!section && (
          <div className="flex items-center gap-2">
            <Shield className="size-4 text-muted-foreground" />
            <h2 className="text-sm font-semibold">{t.settings.roles.title}</h2>
          </div>
        )}
        <div className="flex flex-wrap items-center justify-between gap-2">
          <InputGroup className="min-w-[200px] flex-1 sm:max-w-xs">
            <InputGroupAddon>
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              value={roleSearch}
              onChange={(e) => setRoleSearch(e.target.value)}
              placeholder={t.common.search}
            />
          </InputGroup>
          {canManageUsers && (
            <Button type="button" className="ml-auto" onClick={() => openRoleSheet()}>
              <Plus data-icon="inline-start" />
              <span>{t.settings.roles.add}</span>
            </Button>
          )}
        </div>

        {roles.length === 0 ? (
          <EmptyState icon={Search} title={t.common.noSearchResults} />
        ) : (
        <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,260px),1fr))] gap-3">
          {roles.map((r) => (
            <Card
              key={r.id}
              size="sm"
              onClick={() => openRoleSheet(r)}
              className="cursor-pointer justify-between transition-colors hover:bg-muted/30"
            >
              <CardHeader>
                <div className="flex min-w-0 items-center justify-between gap-2">
                  <CardTitle className="truncate">{r.name}</CardTitle>
                  {r.is_system && (
                    <StatusBadge tone="info" label={t.settings.roles.systemRole} />
                  )}
                </div>
                <CardDescription className="truncate">
                  {r.description?.trim() || "\u00A0"}
                </CardDescription>
              </CardHeader>

              <CardContent className="flex items-center justify-between gap-2">
                <Badge variant="outline" className="font-normal tabular-nums">
                  {isFullAccess(r.permissions)
                    ? t.settings.roles.fullAccess
                    : `${Object.keys(r.permissions ?? {}).length} ${t.settings.roles.permissions.toLowerCase()}`}
                </Badge>
                {!r.is_system && canManageUsers && (
                  <Button
                    type="button"
                    size="icon-sm"
                    variant="destructive"
                    aria-label={t.common.delete}
                    className="shrink-0"
                    onClick={(e) => {
                      e.stopPropagation()
                      setDeleteRoleTarget(r)
                    }}
                  >
                    <Trash2 />
                  </Button>
                )}
              </CardContent>
            </Card>
          ))}
        </div>
        )}
        <InfiniteScrollSentinel
          hasMore={hasMoreRoles}
          loadingMore={loadingMoreRoles}
          variant="card"
          onLoadMore={() => void loadMoreRoles()}
        />
      </section>
      )}

      <UserFormSheet
        open={userSheetOpen}
        onClose={() => setUserSheetOpen(false)}
        editingUser={editingUser}
        username={username}
        setUsername={setUsername}
        password={password}
        setPassword={setPassword}
        displayName={displayName}
        setDisplayName={setDisplayName}
        userRole={userRole}
        setUserRole={setUserRole}
        userStatus={userStatus}
        setUserStatus={setUserStatus}
        canManage={canManageUsers}
        savingUser={savingUser}
        onSubmit={(e) => void handleSaveUser(e)}
      />

      <RoleFormSheet
        open={roleSheetOpen}
        onClose={() => setRoleSheetOpen(false)}
        editingRole={editingRole}
        roleName={roleName}
        setRoleName={setRoleName}
        roleDesc={roleDesc}
        setRoleDesc={setRoleDesc}
        rolePerms={rolePerms}
        setRolePerms={setRolePerms}
        prevDomainPermsRef={prevDomainPermsRef}
        canManage={canManageUsers}
        savingRole={savingRole}
        onSubmit={(e) => void handleSaveRole(e)}
      />

      <UserRoleDeleteSheets
        deleteUserTarget={deleteUserTarget}
        onCloseDeleteUser={() => setDeleteUserTarget(null)}
        onConfirmDeleteUser={() => {
          if (!deleteUserTarget) return
          const id = deleteUserTarget.id
          void deleteUser(id)
            .then(() => {
              setDeleteUserTarget(null)
              setUsers((prev) => prev.filter((u) => u.id !== id))
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        deleteRoleTarget={deleteRoleTarget}
        onCloseDeleteRole={() => setDeleteRoleTarget(null)}
        onConfirmDeleteRole={() => {
          if (!deleteRoleTarget) return
          const id = deleteRoleTarget.id
          void deleteRole(id)
            .then(() => {
              setDeleteRoleTarget(null)
              setRoles((prev) => prev.filter((r) => r.id !== id))
              void reloadUsers({ silent: true })
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
      />
    </div>
  )
}
