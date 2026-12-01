import { createClient, type Client, type Interceptor } from "@connectrpc/connect";
import { createGrpcWebTransport, createConnectTransport } from "@connectrpc/connect-web";
import { PropertyService } from "../gen/property/v1/property_pb";

export type PropertyRpcClient = Client<typeof PropertyService>;

export interface PropertyClientOptions {
  baseUrl: string;
  headers?: Record<string, string>;
  getHeaders?: () => Record<string, string>;
  useGrpcWeb?: boolean;
}

export function createPropertyClient(options: PropertyClientOptions) {
  const baseUrl = options.baseUrl.replace(/\/+$/, "");

  const headerInterceptor: Interceptor = (next) => async (req) => {
    if (options.headers) {
      for (const [key, value] of Object.entries(options.headers)) {
        req.header.set(key, value);
      }
    }
    if (options.getHeaders) {
      for (const [key, value] of Object.entries(options.getHeaders())) {
        if (value) {
          req.header.set(key, value);
        }
      }
    }
    return await next(req);
  };

  const transport = options.useGrpcWeb
    ? createGrpcWebTransport({
        baseUrl,
        useBinaryFormat: true,
        interceptors: [headerInterceptor],
      })
    : createConnectTransport({
        baseUrl,
        useBinaryFormat: true,
        interceptors: [headerInterceptor],
      });

  return createClient(PropertyService, transport);
}
