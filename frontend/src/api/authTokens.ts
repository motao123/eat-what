let appToken: string | null = null
let adminToken: string | null = null

export function getAppToken() {
  return appToken
}

export function setAppToken(token: string | null) {
  appToken = token
}

export function clearAppToken() {
  appToken = null
}

export function getAdminToken() {
  return adminToken
}

export function setAdminToken(token: string | null) {
  adminToken = token
}

export function clearAdminToken() {
  adminToken = null
}
