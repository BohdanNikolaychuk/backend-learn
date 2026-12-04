package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core_jwt "github.com/BohdanNikolaychuk/backend-learn/internal/core/jwt"
	core_logger "github.com/BohdanNikolaychuk/backend-learn/internal/core/logger"
	core_password "github.com/BohdanNikolaychuk/backend-learn/internal/core/password"
	core_postgres_pool "github.com/BohdanNikolaychuk/backend-learn/internal/core/repository/postgres/pool"
	core_token "github.com/BohdanNikolaychuk/backend-learn/internal/core/token"
	core_http_middleware "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/middleware"
	core_http_server "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/server"
	auth_postgres_repository "github.com/BohdanNikolaychuk/backend-learn/internal/features/auth/repository/postgres"
	auth_service "github.com/BohdanNikolaychuk/backend-learn/internal/features/auth/service"
	auth_transport_http "github.com/BohdanNikolaychuk/backend-learn/internal/features/auth/transport/http"
	users_postgres_repository "github.com/BohdanNikolaychuk/backend-learn/internal/features/users/repository/postgres"
	"go.uber.org/zap"
)

func main() {
	// conf, err := config.LoadConfig()
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println("conf connecting ")

	// fmt.Println("db connecting ")
	// pool, err := db.Connect(conf)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println("db connected")

	// userRep := userRep.NewUserRepository(pool)
	// userService := userService.NewUserService(userRep)
	// userTransport := userTransport.NewUserTransport(userService)
	// authRep := authRep.NewAuthRepository(pool)
	// authService := authService.NewAuthService(userRep, authRep, conf.JWTSecret)
	// authTransport := authTransport.NewAuthTransport(authService)

	// fmt.Printf("server started on port: %s\n", conf.ServerPort)

	// http.HandleFunc("POST /user", userTransport.Create)

	// http.HandleFunc("GET /user/{id}", userTransport.GetByID)

	// http.HandleFunc("DELETE /user/{id}", userTransport.DeleteByID)

	// http.HandleFunc("PATCH /user/{id}", userTransport.Update)

	// http.HandleFunc("PATCH /user/{id}/password", userTransport.ChangePassword)

	// // auth
	// http.HandleFunc("POST /auth/login", authTransport.Login)
	// http.HandleFunc("POST /auth/refresh", authTransport.Refresh)
	// http.HandleFunc("POST /auth/logout", authTransport.Logout)

	// http.ListenAndServe(fmt.Sprintf(":%s", conf.ServerPort), nil)

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)

	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())

	if err != nil {
		fmt.Println("failed to init logger ", err)
		os.Exit(1)
	}

	defer logger.Close()

	logger.Debug("initialized postgres connection pool")
	pool, err := core_postgres_pool.NewConnectionPool(
		ctx,
		core_postgres_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool ", zap.Error(err))
	}

	defer pool.Close()

	logger.Debug("initializing feature", zap.String("feature", "auth"))

	usersRepository := users_postgres_repository.NewUsersRepository(pool)
	authRepository := auth_postgres_repository.NewAuthRepository(pool)
	hasher := core_password.NewHasher(core_password.NewConfigMust())
	accessIssuer := core_jwt.NewIssuer(core_jwt.NewConfigMust())
	refreshIssuer := core_token.NewIssuer(core_token.NewConfigMust())
	authService := auth_service.NewAuthService(usersRepository, hasher, accessIssuer, refreshIssuer, authRepository)

	authTransportHTTP := auth_transport_http.NewAuthHTTPHandler(authService)

	logger.Debug("initializing HTTP server")

	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.RateLimit(5, 10),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
		core_http_middleware.MaxBytes(1<<20),
	)

	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(authTransportHTTP.Routes()...)

	httpServer.RegisterAPIRouters(apiVersionRouter)
	if err := httpServer.Run(ctx); err != nil {
		logger.Error("http server run error", zap.Error(err))
	}
}
