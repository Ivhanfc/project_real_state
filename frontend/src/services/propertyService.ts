import type { Property, PropertyFilterParams, CreatePropertyInput } from '@/types/property'
import type { Property as ProtoProperty } from '../../gen/property/v1/property_pb'
import { createPropertyClient } from '../../services/propertyClient'
import {
  createPropertyController,
  type CreatePropertyInput as RpcCreatePropertyInput,
  type PropertyDetailsInput,
} from '../../services/propertyController'
import { apiRequest } from './apiClient'
import { authService } from './authService'

const BACKEND_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

// Instantiate the gRPC-Web client and controller pointing at the Go backend (:8080),
// attaching the logged-in user's Bearer token dynamically on every RPC call.
const rpcClient = createPropertyClient({
  baseUrl: BACKEND_BASE_URL,
  useGrpcWeb: true,
  getHeaders: (): Record<string, string> => {
    const token = authService.getToken()
    return token ? { Authorization: `Bearer ${token}` } : {}
  },
})

const propertyController = createPropertyController(rpcClient)

// Map a Protobuf Property message returned by gRPC-Web into the frontend Property union type.
function fromProtoProperty(pb: ProtoProperty): Property {
  const id = Number(pb.id)
  const base = {
    id,
    agent_id: Number(pb.agentID) || 0,
    name: pb.name,
    description: pb.description,
    address: pb.address,
    zone: pb.zone,
    price_cents: Number(pb.priceCents),
    currency: pb.currency || 'USD',
    is_available: pb.isAvailable,
    size_m2: pb.sizeM2,
    property_images: (pb.propertyImage || []).map((img, index) => ({
      image_id: img.imageID || `img-${id}-${index}`,
      property_id: Number(img.propertyID) || id,
      url: img.url,
      is_cover: img.isCover,
      display_order: img.displayOrder,
    })),
  }

  if (pb.details?.case === 'apartment') {
    return {
      ...base,
      property_type: 'apartment',
      floor: pb.details.value.floor,
      rooms: pb.details.value.rooms,
    }
  }

  if (pb.details?.case === 'landForSale') {
    return {
      ...base,
      property_type: 'land',
      quantity_of_parcels: pb.details.value.quantityOfParcels,
    }
  }

  return {
    ...base,
    property_type: 'house',
    levels: pb.details?.case === 'house' ? pb.details.value.levels : 0,
    bedrooms: pb.details?.case === 'house' ? pb.details.value.bedrooms : 0,
    bathrooms: pb.details?.case === 'house' ? pb.details.value.bathrooms : 0,
  }
}

// Convert frontend form payload into the RPC controller input expected by gRPC-Web.
function toRpcInput(input: CreatePropertyInput): RpcCreatePropertyInput {
  let details: PropertyDetailsInput

  if (input.property_type === 'apartment') {
    details = {
      kind: 'apartment',
      floor: input.floor ?? 0,
      rooms: input.rooms ?? 0,
    }
  } else if (input.property_type === 'land') {
    details = {
      kind: 'land_for_sale',
      quantityOfParcels: input.quantity_of_parcels ?? 0,
    }
  } else {
    details = {
      kind: 'house',
      levels: input.levels ?? 0,
      bedrooms: input.bedrooms ?? 0,
      bathrooms: input.bathrooms ?? 0,
    }
  }

  return {
    name: input.name,
    description: input.description,
    address: input.address,
    zone: input.zone,
    priceCents: BigInt(Math.round(input.price_cents)),
    currency: input.currency || 'USD',
    isAvailable: input.is_available,
    sizeM2: input.size_m2,
    propertyImage: (input.property_images || []).map((img) => ({
      imageID: img.image_id,
      propertyID: BigInt(img.property_id || 0),
      url: img.url,
      isCover: img.is_cover,
      displayOrder: img.display_order,
    })),
    details,
  }
}

// Normalize raw JSON records returned by GET /api/properties so every field has safe defaults.
function normalizeRestProperty(raw: Property): Property {
  return {
    ...raw,
    currency: raw.currency || 'USD',
    zone: raw.zone || '',
    property_type: raw.property_type || 'house',
    property_images: Array.isArray(raw.property_images) ? raw.property_images : [],
  } as Property
}

export const propertyService = {
  // Fetch all properties from the Go REST endpoint and apply client-side catalog filters.
  async getAll(filters?: PropertyFilterParams): Promise<Property[]> {
    const rawList = await apiRequest<Property[]>('/api/properties')
    let list = (rawList || []).map(normalizeRestProperty)

    if (filters?.search) {
      const q = filters.search.toLowerCase()
      list = list.filter(
        (p) =>
          p.name.toLowerCase().includes(q) ||
          p.address.toLowerCase().includes(q) ||
          p.zone.toLowerCase().includes(q)
      )
    }

    if (filters?.zone && filters.zone !== 'all') {
      list = list.filter((p) => p.zone.toLowerCase() === filters.zone?.toLowerCase())
    }

    if (filters?.property_type && filters.property_type !== 'all') {
      list = list.filter((p) => p.property_type === filters.property_type)
    }

    if (filters?.max_price) {
      list = list.filter((p) => p.price_cents <= filters.max_price! * 100)
    }

    return list
  },

  // Fetch a single property by ID via gRPC-Web (PropertyService.GetProperty).
  async getById(id: number): Promise<Property | null> {
    const res = await propertyController.handleGetProperty(BigInt(id))
    if (!res.ok || !res.data) {
      return null
    }
    return fromProtoProperty(res.data)
  },

  // Persist a new property in MariaDB via gRPC-Web (PropertyService.AddProperty).
  async create(propertyData: CreatePropertyInput): Promise<Property> {
    const res = await propertyController.handleAddProperty(toRpcInput(propertyData))
    if (!res.ok || !res.data) {
      throw new Error(res.error || 'Failed to create property')
    }
    return fromProtoProperty(res.data)
  },

  // Update an existing property in MariaDB via gRPC-Web (PropertyService.UpdateProperty).
  async update(id: number, propertyData: CreatePropertyInput): Promise<Property> {
    const res = await propertyController.handleUpdateProperty({
      id: BigInt(id),
      ...toRpcInput(propertyData),
    })
    if (!res.ok || !res.data) {
      throw new Error(res.error || 'Failed to update property')
    }
    return fromProtoProperty(res.data)
  },

  // Delete a property from MariaDB via gRPC-Web (PropertyService.DeleteProperty).
  async delete(id: number): Promise<boolean> {
    const res = await propertyController.handleDeleteProperty(BigInt(id))
    if (!res.ok) {
      throw new Error(res.error || 'Failed to delete property')
    }
    return Boolean(res.data)
  },

  // Return unique non-empty zones present in the database for catalog filtering.
  async getAvailableZones(): Promise<string[]> {
    const list = await this.getAll()
    return Array.from(new Set(list.map((p) => p.zone).filter(Boolean)))
  },
}
