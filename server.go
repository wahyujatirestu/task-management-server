package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/wahyujatirestu/task-management-server/config"
	"github.com/wahyujatirestu/task-management-server/controller"
	"github.com/wahyujatirestu/task-management-server/repository"
	"github.com/wahyujatirestu/task-management-server/routes"
	"github.com/wahyujatirestu/task-management-server/service"
	"github.com/wahyujatirestu/task-management-server/middleware"

	repo "github.com/wahyujatirestu/task-management-server/utils/repository"
	serv "github.com/wahyujatirestu/task-management-server/utils/service"
)

type Server struct {
	userRepo         repository.UserRepository
	userProviderRepo repository.UserProviderRepository
	jwtRepo          repo.RefreshTokenRepository
	jwtSvc           serv.JWTService
	oauth            service.OAuthVerifier
	authService      service.AuthService
	userService      service.UserService
	db               *sqlx.DB        
	engine           *gin.Engine
	host             string
}

func NewServer() *Server {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.DBName)
	db, err := sqlx.Open(cfg.Driver, dsn)
	if err := db.Ping(); err != nil {
		log.Fatalf("database ping failed: %v", err)
	}

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	oauthVerifier := &service.SimpleOAuthVerifier{}

	userRepo := repository.NewUserRepository(db)
	jwtRepo := repo.NewRefreshTokenRepository(db)
	userProviderRepo := repository.NewUserProviderRepository(db)
	jwtSvc := serv.NewJWTService(cfg, jwtRepo, userRepo)
	authService := service.NewAuthService(userRepo, userProviderRepo, jwtSvc, oauthVerifier)
	userService := service.NewUserService(userRepo, userProviderRepo)

	engine := gin.Default()
	host := fmt.Sprintf(":%s", cfg.ApiPort)

	SeedInitialAdmin(userRepo)

	return &Server{
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		jwtRepo:          jwtRepo,
		jwtSvc:           jwtSvc,
		oauth:            oauthVerifier,
		authService:      authService,
		userService:      userService,
		db:               db,
		engine:           engine,
		host:             host,
	}
}

func (s *Server) SetupRoutes() {
	apiV1 := s.engine.Group("/api/v1")

	authMw := middleware.NewAuthMiddleware(s.jwtSvc)

	authController := controller.NewAuthController(s.authService, s.userService)
	userController := controller.NewUserController(s.userService)

	routes.UserRoute(apiV1, userController, authMw)

	routes.AuthRoutes(apiV1, authMw, authController)
}

func (s *Server) Run() {
	s.SetupRoutes()
	if err := s.engine.Run(s.host); err != nil {
		log.Fatalf("failed to start server %s: %v", s.host, err)
	}
}

func (s *Server) Close() {
	if s.db != nil {
		s.db.Close()
	}
}
