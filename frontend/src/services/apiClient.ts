const BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export async function apiRequest<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
  const url = `${BASE_URL}${endpoint.startsWith('/') ? endpoint : `/${endpoint}`}`
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...((options.headers as Record<string, string>) || {}),
  }

  const response = await fetch(url, { ...options, headers })
  if (!response.ok) {
    let errorMessage = response.statusText
    const rawText = await response.text()
    if (rawText) {
      try {
        const parsed = JSON.parse(rawText) as { error?: string }
        errorMessage = parsed.error || rawText
      } catch {
        errorMessage = rawText
      }
    }
    throw new Error(errorMessage || `API error (${response.status})`)
  }
  return response.json()
}
