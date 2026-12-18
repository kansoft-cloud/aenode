export interface AuthUser {
  id: string
  username: string
  display_name: string
  role_id: string
  role?: {
    id: string
    name: string
    permissions?: Record<string, string>
  } | null
  status: string
}
