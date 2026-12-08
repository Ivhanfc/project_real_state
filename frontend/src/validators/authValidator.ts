// Validation rules for the login and account registration forms.

import type { UserRole } from '@/types/user'
import { isEmpty, isValidEmail, isValidPhone, type ValidationErrors } from './common'

export interface LoginFormValues {
  email: string
  password: string
}

export interface RegisterFormValues {
  firstName: string
  lastName: string
  phone: string
  email: string
  password: string
  role: UserRole
  licenseNumber: string
  agentType: string
}

// Validates credentials before submitting the login form.
export function validateLoginForm(data: LoginFormValues): ValidationErrors {
  const errors: ValidationErrors = {}

  if (isEmpty(data.email)) {
    errors.email = 'El correo electrónico es obligatorio.'
  } else if (!isValidEmail(data.email)) {
    errors.email = 'Ingresa un correo electrónico válido.'
  }

  if (isEmpty(data.password)) {
    errors.password = 'La contraseña es obligatoria.'
  } else if (data.password.length < 6) {
    errors.password = 'La contraseña debe tener al menos 6 caracteres.'
  }

  return errors
}

// Validates user and agent registration fields before submitting the form.
export function validateRegisterForm(data: RegisterFormValues): ValidationErrors {
  const errors: ValidationErrors = {}

  const firstName = data.firstName.trim()
  if (firstName.length === 0) {
    errors.firstName = 'El nombre es obligatorio.'
  } else if (firstName.length < 2) {
    errors.firstName = 'El nombre debe tener al menos 2 caracteres.'
  } else if (firstName.length > 60) {
    errors.firstName = 'El nombre no puede superar 60 caracteres.'
  }

  const lastName = data.lastName.trim()
  if (lastName.length === 0) {
    errors.lastName = 'El apellido es obligatorio.'
  } else if (lastName.length < 2) {
    errors.lastName = 'El apellido debe tener al menos 2 caracteres.'
  } else if (lastName.length > 60) {
    errors.lastName = 'El apellido no puede superar 60 caracteres.'
  }

  // Phone is optional, but when provided it must match a valid phone format.
  if (!isEmpty(data.phone) && !isValidPhone(data.phone)) {
    errors.phone = 'Ingresa un teléfono válido (7 a 20 caracteres numéricos).'
  }

  if (isEmpty(data.email)) {
    errors.email = 'El correo electrónico es obligatorio.'
  } else if (!isValidEmail(data.email)) {
    errors.email = 'Ingresa un correo electrónico válido.'
  }

  if (isEmpty(data.password)) {
    errors.password = 'La contraseña es obligatoria.'
  } else if (data.password.length < 6) {
    errors.password = 'La contraseña debe tener al menos 6 caracteres.'
  } else if (data.password.length > 72) {
    errors.password = 'La contraseña no puede superar 72 caracteres.'
  }

  // Additional required fields when registering an agent account.
  if (data.role === 'agent') {
    const license = data.licenseNumber.trim()
    if (license.length === 0) {
      errors.licenseNumber = 'El número de licencia es obligatorio para agentes.'
    } else if (license.length < 3 || license.length > 40) {
      errors.licenseNumber = 'La licencia debe tener entre 3 y 40 caracteres.'
    }

    const agentType = data.agentType.trim()
    if (agentType.length === 0) {
      errors.agentType = 'El tipo de agente es obligatorio.'
    } else if (agentType.length > 40) {
      errors.agentType = 'El tipo de agente no puede superar 40 caracteres.'
    }
  }

  return errors
}
