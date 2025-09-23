package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/wahyujatirestu/task-management-server/config"
	"github.com/wahyujatirestu/task-management-server/controller"
	"github.com/wahyujatirestu/task-management-server/middleware"
	"github.com/wahyujatirestu/task-management-server/repository"
	"github.com/wahyujatirestu/task-management-server/routes"
	"github.com/wahyujatirestu/task-management-server/service"

	repo "github.com/wahyujatirestu/task-management-server/utils/repository"
	serv "github.com/wahyujatirestu/task-management-server/utils/service"
)

type Server struct {
	userRepo         	repository.UserRepository
	userProviderRepo 	repository.UserProviderRepository
	workspace 		 	repository.WorkspaceRepository
	wsMemberRepo     	repository.WorkspaceMemberRepository
	projectAccessRepo   repository.ProjectAccessRepository
	jwtRepo          	repo.RefreshTokenRepository
	jwtSvc           	serv.JWTService
	oauth            	service.OAuthVerifier
	authService      	service.AuthService
	userService      	service.UserService
	workspaceService 	service.WorkspaceService
	db               	*sqlx.DB        
	engine           	*gin.Engine
	host             	string
	cfg              	*config.Config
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
	workspace := repository.NewWorkspaceRepository(db)
	wsMember := repository.NewWorkspaceMemberRepository(db)
	projectAccessRepo := repository.NewProjectAccessRepository(db)
	jwtSvc := serv.NewJWTService(cfg, jwtRepo, userRepo)
	authService := service.NewAuthService(userRepo, userProviderRepo, jwtSvc, oauthVerifier)
	userService := service.NewUserService(userRepo, userProviderRepo)
	workspaceService := service.NewWorkspaceService(workspace, wsMember, projectAccessRepo)

	engine := gin.Default()

	engine.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"}, // frontend
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	host := fmt.Sprintf(":%s", cfg.ApiPort)

	SeedInitialAdmin(userRepo)

	return &Server{
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		workspace:        workspace,
		wsMemberRepo:     wsMember,
		projectAccessRepo: projectAccessRepo,
		jwtRepo:          jwtRepo,
		jwtSvc:           jwtSvc,
		oauth:            oauthVerifier,
		authService:      authService,
		userService:      userService,
		workspaceService: workspaceService,
		db:               db,
		engine:           engine,
		host:             host,
		cfg:              cfg,
	}
}

func (s *Server) SetupRoutes() {
	apiV1 := s.engine.Group("/api/v1")

	authMw := middleware.NewAuthMiddleware(s.jwtSvc)

	authController := controller.NewAuthController(s.authService, s.userService, s.cfg.OAuthConfig, s.jwtSvc)
	userController := controller.NewUserController(s.userService)
	workspaceController := controller.NewWorkspaceController(s.workspaceService)

	
	routes.AuthRoutes(apiV1, authMw, authController)
	routes.UserRoute(apiV1, userController, authMw)	
	routes.WorkspaceRoute(apiV1, authMw, workspaceController)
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
