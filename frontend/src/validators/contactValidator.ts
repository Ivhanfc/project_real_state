// Validation rules for the buyer contact / visit request form.

import { isEmpty } from './common'

// Returns an error message string, or null when the contact message is valid.
export function validateContactMessage(message: string): string | null {
  if (isEmpty(message)) {
    return 'Escribe un mensaje para el agente antes de enviar.'
  }

  const trimmedLength = message.trim().length

  if (trimmedLength < 10) {
    return 'El mensaje debe tener al menos 10 caracteres.'
  }

  if (trimmedLength > 500) {
    return 'El mensaje no puede superar los 500 caracteres.'
  }

  return null
}
