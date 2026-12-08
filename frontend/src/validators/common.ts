// Shared validation types and reusable helper functions for all frontend forms.

export type ValidationErrors = Record<string, string>

// Returns true when at least one field has a validation error.
export function hasErrors(errors: ValidationErrors): boolean {
  return Object.keys(errors).length > 0
}

// Returns true when a string is empty or contains only whitespace.
export function isEmpty(value: string): boolean {
  return value.trim().length === 0
}

// Validates a standard email format (user@domain.tld).
export function isValidEmail(email: string): boolean {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email.trim())
}

// Validates that a URL uses http:// or https:// and has a valid structure.
export function isValidUrl(url: string): boolean {
  try {
    const parsed = new URL(url.trim())
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}

// Validates an optional phone number (7 to 20 allowed phone characters).
export function isValidPhone(phone: string): boolean {
  const phoneRegex = /^[0-9+\-\s()]{7,20}$/
  return phoneRegex.test(phone.trim())
}

// Validates a finite number strictly greater than zero (allows decimals).
export function isPositiveNumber(value: number): boolean {
  return typeof value === 'number' && Number.isFinite(value) && value > 0
}

// Validates a whole number greater than or equal to 1.
export function isPositiveInteger(value: number): boolean {
  return Number.isInteger(value) && value >= 1
}
