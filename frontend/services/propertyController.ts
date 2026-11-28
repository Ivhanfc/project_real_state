// frontend/src/controllers/propertyController.ts
import { create } from "@bufbuild/protobuf";
import { FieldMaskSchema } from "@bufbuild/protobuf/wkt";
import { ConnectError } from "@connectrpc/connect";
import {
  PropertySchema,
  PropertyImageSchema,
  HouseDetailsSchema,
  ApartmentDetailsSchema,
  LandForSaleDetailsSchema,
  AddPropertyRequestSchema,
  GetPropertyRequestSchema,
  UpdatePropertyRequestSchema,
  type Property,
} from "../gen/property/v1/property_pb";
import type { PropertyRpcClient } from "./propertyClient";

export type PropertyDetailsInput =
  | {
      kind: "house";
      levels: number;
      bedrooms: number;
      bathrooms: number;
    }
  | {
      kind: "apartment";
      floor: number;
      rooms: number;
    }
  | {
      kind: "land_for_sale";
      quantityOfParcels: number;
    };

export interface PropertyImageInput {
  imageID: string;
  propertyID?: bigint;
  url: string;
  isCover: boolean;
  displayOrder: number;
}

export interface CreatePropertyInput {
  name: string;
  description: string;
  address: string;
  zone: string;
  priceCents: bigint;
  currency: string;
  isAvailable: boolean;
  sizeM2: number;
  propertyImage?: PropertyImageInput[];
  details?: PropertyDetailsInput;
}

export interface UpdatePropertyInput extends Partial<CreatePropertyInput> {
  id: bigint;
  updateMaskPaths?: string[];
}

export interface ControllerResult<T> {
  ok: boolean;
  data?: T;
  error?: string;
  code?: string;
}

function formatConnectError(err: unknown, fallbackMessage: string) {
  if (err instanceof ConnectError) {
    return {
      error: err.rawMessage || fallbackMessage,
      code: String(err.code),
    };
  }
  return {
    error: err instanceof Error ? err.message : fallbackMessage,
    code: "UNKNOWN",
  };
}

function buildDetails(details?: PropertyDetailsInput) {
  if (!details) return undefined;

  if (details.kind === "house") {
    return {
      case: "house" as const,
      value: create(HouseDetailsSchema, {
        levels: details.levels,
        bedrooms: details.bedrooms,
        bathrooms: details.bathrooms,
      }),
    };
  }

  if (details.kind === "apartment") {
    return {
      case: "apartment" as const,
      value: create(ApartmentDetailsSchema, {
        floor: details.floor,
        rooms: details.rooms,
      }),
    };
  }

  return {
    case: "landForSale" as const,
    value: create(LandForSaleDetailsSchema, {
      quantityOfParcels: details.quantityOfParcels,
    }),
  };
}

function buildImages(images?: PropertyImageInput[]) {
  if (!images?.length) return [];
  return images.map((img) =>
    create(PropertyImageSchema, {
      imageID: img.imageID,
      propertyID: img.propertyID ?? 0n,
      url: img.url,
      isCover: img.isCover,
      displayOrder: img.displayOrder,
    })
  );
}

export function createPropertyController(client: PropertyRpcClient) {
  async function handleAddProperty(
    input: CreatePropertyInput
  ): Promise<ControllerResult<Property>> {
    try {
      const property = create(PropertySchema, {
        name: input.name,
        description: input.description,
        address: input.address,
        zone: input.zone,
        priceCents: input.priceCents,
        currency: input.currency,
        isAvailable: input.isAvailable,
        sizeM2: input.sizeM2,
        propertyImage: buildImages(input.propertyImage),
        details: buildDetails(input.details),
      });

      const req = create(AddPropertyRequestSchema, { property });
      const res = await client.addProperty(req);

      return { ok: true, data: res.property };
    } catch (err) {
      return { ok: false, ...formatConnectError(err, "No se pudo crear la propiedad") };
    }
  }

  async function handleGetProperty(id: bigint): Promise<ControllerResult<Property>> {
    try {
      const req = create(GetPropertyRequestSchema, { id });
      const res = await client.getProperty(req);

      return { ok: true, data: res.property };
    } catch (err) {
      return { ok: false, ...formatConnectError(err, "No se pudo obtener la propiedad") };
    }
  }

  async function handleUpdateProperty(
    input: UpdatePropertyInput
  ): Promise<ControllerResult<Property>> {
    try {
      const property = create(PropertySchema, {
        id: input.id,
        name: input.name ?? "",
        description: input.description ?? "",
        address: input.address ?? "",
        zone: input.zone ?? "",
        priceCents: input.priceCents ?? 0n,
        currency: input.currency ?? "",
        isAvailable: input.isAvailable ?? false,
        sizeM2: input.sizeM2 ?? 0,
        propertyImage: buildImages(input.propertyImage),
        details: buildDetails(input.details),
      });

      const req = create(UpdatePropertyRequestSchema, {
        property,
        updateMask: input.updateMaskPaths
          ? create(FieldMaskSchema, { paths: input.updateMaskPaths })
          : undefined,
      });
      const res = await client.updateProperty(req);

      return { ok: true, data: res.property };
    } catch (err) {
      return { ok: false, ...formatConnectError(err, "No se pudo actualizar la propiedad") };
    }
  }

  async function handleDeleteProperty(id: bigint): Promise<ControllerResult<boolean>> {
    try {
      const req = create(GetPropertyRequestSchema, { id });
      const res = await client.deleteProperty(req);

      return { ok: true, data: Boolean(res.value) };
    } catch (err) {
      return { ok: false, ...formatConnectError(err, "No se pudo eliminar la propiedad") };
    }
  }

  return {
    handleAddProperty,
    handleGetProperty,
    handleUpdateProperty,
    handleDeleteProperty,
  };
}