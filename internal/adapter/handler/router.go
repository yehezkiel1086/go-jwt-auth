package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/config"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/domain"
)

type Router struct {
	r *gin.Engine
}

func NewRouter(
	jwtConfig *config.JWT,
	userHandler *UserHandler,
	authHandler *AuthHandler,
) (*Router, error) {
	r := gin.New()

	
	// public routes
	pb := r.Group("/api/v1")
	{
		// register
		pb.POST("/register", userHandler.CreateUser)
	}

	// auth routes
	au := pb.Group("/auth")
	{
		// auth
		au.POST("/login", authHandler.Login)
		au.POST("/refresh", authHandler.RefreshToken)
		au.POST("/logout", AuthMiddleware(jwtConfig), authHandler.Logout)
	}

	// user routes
	us := pb.Group("/users", AuthMiddleware(jwtConfig))
	{
		// users
		us.GET("/:id", SelfOrAdminMiddleware(), userHandler.GetUserByID)
		us.PUT("/:id", SelfOrAdminMiddleware(), userHandler.UpdateUserByID)
		us.DELETE("/:id", SelfOrAdminMiddleware(), userHandler.DeleteUserByID)
	}
	
	// admin routes
	ad := pb.Group("/admin", AuthMiddleware(jwtConfig), RoleMiddleware(domain.AdminRole))
	{
		// users
		ad.GET("/users", userHandler.GetUsers)
		ad.GET("/users/:id", userHandler.GetUserByID)
		ad.DELETE("/users/:id", userHandler.DeleteUserByID)
	}

	return &Router{r: r}, nil
}

func (r *Router) Run(conf *config.HTTP) error {
	addr := conf.Host + ":" + conf.Port
	return r.r.Run(addr)
}