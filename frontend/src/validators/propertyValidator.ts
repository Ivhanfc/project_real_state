// Validation rules shared by both CreatePropertyPage and EditPropertyPage.

import type { PropertyType } from '@/types/property'
import {
  isEmpty,
  isPositiveInteger,
  isPositiveNumber,
  isValidUrl,
  type ValidationErrors,
} from './common'

export interface PropertyFormValues {
  name: string
  description: string
  address: string
  zone: string
  price: number
  size_m2: number
  property_type: PropertyType
  imageUrl: string
  bedrooms: number
  bathrooms: number
  levels: number
  floor: number
  rooms: number
  quantity_of_parcels: number
}

const VALID_PROPERTY_TYPES: PropertyType[] = ['house', 'apartment', 'land']

// Validates base property fields and type-specific technical details.
export function validatePropertyForm(data: PropertyFormValues): ValidationErrors {
  const errors: ValidationErrors = {}

  const name = data.name.trim()
  if (name.length === 0) {
    errors.name = 'El título de la propiedad es obligatorio.'
  } else if (name.length < 4 || name.length > 120) {
    errors.name = 'El título debe tener entre 4 y 120 caracteres.'
  }

  if (!VALID_PROPERTY_TYPES.includes(data.property_type)) {
    errors.property_type = 'Selecciona un tipo de inmueble válido.'
  }

  const address = data.address.trim()
  if (address.length === 0) {
    errors.address = 'La dirección es obligatoria.'
  } else if (address.length < 5 || address.length > 180) {
    errors.address = 'La dirección debe tener entre 5 y 180 caracteres.'
  }

  const zone = data.zone.trim()
  if (zone.length === 0) {
    errors.zone = 'La zona o distrito es obligatoria.'
  } else if (zone.length < 2 || zone.length > 80) {
    errors.zone = 'La zona debe tener entre 2 y 80 caracteres.'
  }

  if (!isPositiveNumber(data.price)) {
    errors.price = 'El precio debe ser un número mayor a 0.'
  } else if (data.price > 100_000_000) {
    errors.price = 'El precio supera el límite permitido.'
  }

  if (!isPositiveNumber(data.size_m2)) {
    errors.size_m2 = 'El área debe ser un número mayor a 0.'
  } else if (data.size_m2 > 1_000_000) {
    errors.size_m2 = 'El área supera el límite permitido.'
  }

  if (isEmpty(data.imageUrl)) {
    errors.imageUrl = 'La URL de la imagen de portada es obligatoria.'
  } else if (!isValidUrl(data.imageUrl)) {
    errors.imageUrl = 'Ingresa una URL válida que empiece con http:// o https://.'
  }

  const description = data.description.trim()
  if (description.length === 0) {
    errors.description = 'La descripción es obligatoria.'
  } else if (description.length < 10) {
    errors.description = 'La descripción debe tener al menos 10 caracteres.'
  } else if (description.length > 2000) {
    errors.description = 'La descripción no puede superar 2000 caracteres.'
  }

  // Validate fields specific to the selected property type.
  if (data.property_type === 'house') {
    if (!isPositiveInteger(data.bedrooms) || data.bedrooms > 50) {
      errors.bedrooms = 'Ingresa un número entero entre 1 y 50.'
    }
    if (!isPositiveInteger(data.bathrooms) || data.bathrooms > 50) {
      errors.bathrooms = 'Ingresa un número entero entre 1 y 50.'
    }
    if (!isPositiveInteger(data.levels) || data.levels > 20) {
      errors.levels = 'Ingresa un número entero entre 1 y 20.'
    }
  }

  if (data.property_type === 'apartment') {
    if (!isPositiveInteger(data.floor) || data.floor > 200) {
      errors.floor = 'Ingresa un número de piso entre 1 y 200.'
    }
    if (!isPositiveInteger(data.rooms) || data.rooms > 50) {
      errors.rooms = 'Ingresa un número entero entre 1 y 50.'
    }
  }

  if (data.property_type === 'land') {
    if (!isPositiveInteger(data.quantity_of_parcels) || data.quantity_of_parcels > 1000) {
      errors.quantity_of_parcels = 'Ingresa un número entero entre 1 y 1000.'
    }
  }

  return errors
}
