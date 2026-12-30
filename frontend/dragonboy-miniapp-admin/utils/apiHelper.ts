export function getAuthHeader(token?: string) {
  return token ? { headers: { Authorization: `Bearer ${token}` } } : {};
}
