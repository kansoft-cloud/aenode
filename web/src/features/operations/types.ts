export interface RefItem {
  id: string
  name: string
  code?: string
}

export interface PointRef {
  id: string
  name: string
  code?: string
  role?: string
  data_type?: string
  unit?: string
  value?: unknown
  reported_at?: string
  config?: string
}

export interface OperationDeviceItem {
  id: string
  name: string
  description?: string
  is_enabled: boolean
  is_online: boolean
  display_order: number
  type?: RefItem
  zone?: RefItem
  controller?: RefItem & { is_online: boolean; is_enabled?: boolean }
  primary_control?: PointRef
  primary_state?: PointRef
  other_points: PointRef[]
}

export interface ZoneItem {
  id: string
  name: string
  description?: string
  type_id?: string
  type?: RefItem
  parent_id?: string
  parent?: RefItem
  display_order?: number
  child_count?: number
  device_count: number
  breadcrumbs?: RefItem[]
}

export interface ZoneOrderItem {
  id: string
  name: string
  type_id?: string
  type?: RefItem
  parent_id?: string
  display_order: number
  child_count?: number
  device_count: number
}

export interface ZoneOrderInputItem {
  id: string
  parent_id: string | null
}

export interface DeviceItem {
  id: string
  name: string
  description?: string
  type_id?: string
  zone_id?: string
  is_enabled: boolean
  display_order?: number
  primary_feedback_io_point_id?: string
  primary_command_io_point_id?: string
  type?: RefItem
  zone?: RefItem
  io_points?: PointRef[]
  io_point_count: number
}

export interface DeviceOrderItem {
  id: string
  name: string
  is_enabled: boolean
  display_order: number
  type?: RefItem
  zone?: RefItem
  io_point_count: number
}

export interface AvailableIOPoint {
  id: string
  controller_id: string
  code: string
  name: string
  role: string
  data_type: string
  access_mode: string
  unit?: string
  controller?: RefItem
}
