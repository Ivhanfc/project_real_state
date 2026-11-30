package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	propertyv1 "project_real_state/contracts/gen/property/v1"
	"project_real_state/controllers"
	"project_real_state/external/mysql"
	propertymethods "project_real_state/external/mysql/property_methods"
	"strconv"
	"time"

	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

const defaultDevAgentID uint = 101

// agentAuthInterceptor extracts the agent ID from incoming gRPC metadata
// ("x-agent-id") and injects it into the request context. In local development,
// it falls back to defaultDevAgentID when the header is omitted.
func agentAuthInterceptor(
	ctx context.Context,
	req any,
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	agentID := defaultDevAgentID

	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("x-agent-id"); len(values) > 0 {
			if parsed, err := strconv.ParseUint(values[0], 10, 64); err == nil && parsed > 0 {
				agentID = uint(parsed)
			}
		}
	}

	ctxWithAgent := context.WithValue(ctx, "agentID", agentID)
	return handler(ctxWithAgent, req)
}

func main() {
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(agentAuthInterceptor),
	)

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	DBConn, err := mysql.ConnectionDB(ctx)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer DBConn.Close()

	// Ensure the properties table and all required columns exist before serving traffic.
	if err := mysql.EnsureSchema(ctx, DBConn); err != nil {
		log.Fatalf("failed to initialize db schema: %v", err)
	}

	propertyRepo := propertymethods.NewPropertyAdapter(DBConn)
	propertyHandler := controllers.NewPropertyHandler(propertyRepo)

	propertyv1.RegisterPropertyServiceServer(grpcServer, propertyHandler)
	reflection.Register(grpcServer)

	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("failed to Listen %v \n", err.Error())
			return
		}
		fmt.Printf("Native gRPC server listen at %v \n", lis.Addr())
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v \n", err.Error())
		}
	}()

	wrappedGrpc := grpcweb.WrapServer(
		grpcServer,
		grpcweb.WithOriginFunc(func(origin string) bool { return true }),
		grpcweb.WithAllowedRequestHeaders([]string{"*"}),
	)

	httpServer := &http.Server{
		Addr: ":8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Handle the REST listing endpoint first so its CORS preflights are never intercepted by grpc-web.
			if r.URL.Path == "/api/properties" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, x-agent-id")

				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				if r.Method != http.MethodGet {
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}

				properties, err := propertyRepo.GetAll(r.Context())
				if err != nil {
					http.Error(w, fmt.Sprintf("failed to list properties: %v", err), http.StatusInternalServerError)
					return
				}

				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(properties); err != nil {
					log.Printf("failed to encode properties response: %v", err)
				}
				return
			}

			// Route gRPC-Web requests and their CORS preflights to the gRPC-Web wrapper.
			if wrappedGrpc.IsGrpcWebRequest(r) || wrappedGrpc.IsAcceptableGrpcCorsRequest(r) {
				wrappedGrpc.ServeHTTP(w, r)
				return
			}

			http.NotFound(w, r)
		}),
	}

	log.Println("server listen at :8080")
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("Failed to serve %v \n ", err.Error())
	}
}
