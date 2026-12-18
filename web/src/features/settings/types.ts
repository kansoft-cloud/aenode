export interface RoleItem {
  id: string
  name: string
  description?: string
  permissions: Record<string, string>
  is_system: boolean
}

export interface UserItem {
  id: string
  username: string
  display_name: string
  role_id: string
  status: string
  is_system?: boolean
  role?: RoleItem
}

export interface CatalogTypeItem {
  id: string
  name: string
  description?: string
}

export type CatalogKind = "zone" | "device" | "controller"

export interface CloudConfig {
  cloud_url: string
  token_prefix?: string
  public_url?: string
  node_code?: string
  node_name?: string
  is_configured: boolean
  is_connected: boolean
  auth_error?: string
  status: "connected" | "configured" | "unconfigured" | "unauthorized" | string
}
