package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"project_real_state/auth"
	propertyv1 "project_real_state/contracts/gen/property/v1"
	"project_real_state/controllers"
	"project_real_state/external/mysql"
	propertymethods "project_real_state/external/mysql/property_methods"
	usermethods "project_real_state/external/mysql/user_methods"
	"project_real_state/repository"
	"strings"
	"time"
	"strconv"
	propmodels "project_real_state/models/property"

	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// newAuthInterceptor strictly validates incoming Bearer JWTs from real logged-in accounts
// and injects userID, userRole, and agentID (only for verified agents in MariaDB) into context.
func newAuthInterceptor(userRepo repository.UserRepository) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if authHeaders := md.Get("authorization"); len(authHeaders) > 0 {
				raw := strings.TrimSpace(authHeaders[0])
				if len(raw) > 7 && strings.EqualFold(raw[:7], "Bearer ") {
					token := strings.TrimSpace(raw[7:])
					claims, err := auth.ParseToken(token)
					if err != nil {
						return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
					}

					ctx = context.WithValue(ctx, "userID", claims.UserID)
					ctx = context.WithValue(ctx, "userRole", claims.Role)

					isAgent, err := userRepo.IsAgent(ctx, claims.UserID)
					if err != nil {
						return nil, status.Errorf(codes.Internal, "failed verifying agent role: %v", err)
					}
					if isAgent {
						ctx = context.WithValue(ctx, "agentID", claims.UserID)
					}
					return handler(ctx, req)
				}
			}
		}

		return handler(ctx, req)
	}
}

func setRestCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	DBConn, err := mysql.ConnectionDB(ctx)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer DBConn.Close()

	// Ensure users, agents, properties, contact_requests, and leads tables exist before serving traffic.
	if err := mysql.EnsureSchema(ctx, DBConn); err != nil {
		log.Fatalf("failed to initialize db schema: %v", err)
	}

	userRepo := usermethods.NewUserAdapter(DBConn)
	propertyRepo := propertymethods.NewPropertyAdapter(DBConn)

	propertyHandler := controllers.NewPropertyHandler(propertyRepo)
	authHandler := controllers.NewAuthHandler(userRepo, propertyRepo)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(newAuthInterceptor(userRepo)),
	)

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
			// Handle REST API endpoints before grpc-web so CORS preflights are handled cleanly.
			if strings.HasPrefix(r.URL.Path, "/api/") {
				setRestCORS(w)
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}

				switch {
				case r.URL.Path == "/api/properties":
					if r.Method != http.MethodGet {
						http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
						return
					}
					q := r.URL.Query()
					page, _ := strconv.Atoi(q.Get("page"))
					limit, _ := strconv.Atoi(q.Get("limit"))
					maxPrice, _ := strconv.ParseInt(q.Get("max_price"), 10, 64)

					result, err := propertyRepo.ListPaginated(r.Context(), propmodels.PropertyListFilter{
						Page:          page,
						Limit:         limit,
						Search:        q.Get("search"),
						Zone:          q.Get("zone"),
						PropertyType:  q.Get("property_type"),
						MaxPriceCents: maxPrice * 100,
					})

					if err != nil {
						http.Error(w, fmt.Sprintf("failed to list properties: %v", err), http.StatusInternalServerError)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(result); err!=nil {
						log.Printf("failed to encode properties response: %v", err)
					}
					return

				case r.URL.Path == "/api/properties/zones":
					if r.Method != http.MethodGet {
						http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
						return
					}

					zones, err := propertyRepo.GetZones(r.Context())
					if err != nil {
						http.Error(w, fmt.Sprintf("failed to list zones: %v", err), http.StatusInternalServerError)
						return
					}

					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(zones)
					return

				case strings.HasPrefix(r.URL.Path, "/api/properties/") && strings.HasSuffix(r.URL.Path, "/view"):
					authHandler.HandleRecordPropertyView(w, r)
					return

				case r.URL.Path == "/api/auth/register":
					authHandler.HandleRegister(w, r)
					return

				case r.URL.Path == "/api/auth/login":
					authHandler.HandleLogin(w, r)
					return

				case r.URL.Path == "/api/auth/me":
					authHandler.HandleMe(w, r)
					return

				case strings.HasPrefix(r.URL.Path, "/api/agents/"):
					authHandler.HandleGetAgent(w, r)
					return

				case r.URL.Path == "/api/contact-requests":
					authHandler.HandleCreateContactRequest(w, r)
					return

				case r.URL.Path == "/api/agent/leads":
					authHandler.HandleGetAgentLeads(w, r)
					return

				default:
					http.NotFound(w, r)
					return
				}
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
