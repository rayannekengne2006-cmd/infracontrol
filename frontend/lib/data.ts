export type DeviceStatus = 'en-ligne' | 'degrade' | 'hors-ligne' | 'maintenance' | 'inconnu'
export type DeviceType = 'Routeur' | 'Commutateur' | 'Pare-feu' | "Point d'accès" | 'Serveur' | 'Ordinateur'

export type Device = {
  id: string
  hostname: string
  type: DeviceType
  vendor: string
  model: string
  ip: string
  site: string
  firmware: string
  status: DeviceStatus
  cpu?: number
  memory?: number
  uptime: string
}

export type Severity = 'critique' | 'majeure' | 'mineure' | 'info'

export type Alert = {
  id: string
  title: string
  source: string
  severity: Severity
  time: string
  description: string
  acknowledged: boolean
}

export type Vlan = {
  id: number
  name: string
  subnet: string
  gateway: string
  site: string
  used: number
  total: number
  dhcp: boolean
}

export type AuditAction = 'config' | 'connexion' | 'creation' | 'suppression' | 'systeme'

export type AuditEntry = {
  id: string
  timestamp: string
  user: string
  action: AuditAction
  target: string
  detail: string
  ip: string
  result: 'succes' | 'echec'
}

export type Site = {
  name: string
  devices: number
  latency: number
  availability: number
  status: DeviceStatus
}
