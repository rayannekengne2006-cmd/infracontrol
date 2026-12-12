export const adminTokenStorageKey = 'infracontrol-admin-token'
export const adminSessionExpiredEvent = 'infracontrol:admin-session-expired'

export function getApiURL() {
  const configuredURL = process.env.NEXT_PUBLIC_API_URL
  if (configuredURL) return configuredURL.replace(/\/+$/, '')
  if (typeof window !== 'undefined') {
    return `${window.location.protocol}//${window.location.hostname}:8080`
  }
  return 'http://localhost:8080'
}

type LoginResponse = {
  token?: string
  message?: string
}

export function getStoredAdminToken() {
  return sessionStorage.getItem(adminTokenStorageKey)
}

export function clearStoredAdminToken() {
  sessionStorage.removeItem(adminTokenStorageKey)
  window.dispatchEvent(new Event(adminSessionExpiredEvent))
}

export async function loginAdmin(username: string, password: string) {
  const response = await fetch(`${getApiURL()}/api/v1/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  const result = (await response.json()) as LoginResponse
  if (!response.ok || !result.token) {
    throw new Error(result.message ?? 'Identifiants invalides ou API indisponible.')
  }

  sessionStorage.setItem(adminTokenStorageKey, result.token)
  return result.token
}
