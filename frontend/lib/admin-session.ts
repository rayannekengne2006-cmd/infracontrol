export const apiURL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080'
export const adminTokenStorageKey = 'infracontrol-admin-token'

type LoginResponse = {
  token?: string
  message?: string
}

export function getStoredAdminToken() {
  return sessionStorage.getItem(adminTokenStorageKey)
}

export function clearStoredAdminToken() {
  sessionStorage.removeItem(adminTokenStorageKey)
}

export async function loginAdmin(username: string, password: string) {
  const response = await fetch(`${apiURL}/api/v1/auth/login`, {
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
