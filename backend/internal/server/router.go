// Package server builds the Gin router: middleware first, then the routes.
package server

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"

	_ "projectsphere/backend/apidocs" // the generated Swagger documentation
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/handlers"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/security"
	"projectsphere/backend/internal/services"
	"projectsphere/backend/internal/storage"
)

// NewRouter connects every URL of the API to its handler.
func NewRouter(cfg config.Config, log *slog.Logger, db handlers.Pinger, client *ent.Client) (*gin.Engine, error) {
	// Gin's own debug output is only useful during development.
	if cfg.AppEnv != config.EnvDevelopment {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Believe the X-Forwarded-For header only from known proxies. Otherwise
	// anyone could fake their IP address and avoid the login limit.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("TRUSTED_PROXIES is invalid: %w", err)
	}

	// Order matters: each middleware wraps the ones after it. The ID comes first
	// so that every log line has it, and Recovery sits inside Logger so that a
	// request that panicked is still logged.
	router.Use(
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Recovery(log),
		middleware.ErrorHandler(log),
	)

	// Unknown URLs use the same JSON error shape as everything else.
	router.NoRoute(func(c *gin.Context) {
		_ = c.Error(apperror.NotFound("This endpoint does not exist."))
	})

	// Build the layers from the inside out: repositories, services, handlers.
	store := repositories.NewStore(client)
	settingsService := services.NewSettingsService(store)
	tenantService := services.NewTenantService(store)
	secrets, err := security.NewSecretBox(cfg.JWTSecret)
	if err != nil {
		return nil, err
	}
	authService, err := services.NewAuthService(store, security.NewTokenManager(cfg.JWTSecret), settingsService, secrets)
	if err != nil {
		return nil, err
	}

	health := handlers.NewHealthHandler(log, db)
	auth := handlers.NewAuthHandler(authService)
	tenants := handlers.NewTenantHandler(tenantService)
	platformPages := handlers.NewPlatformHandler(tenantService, settingsService, services.NewActivityService(store))
	support := handlers.NewSupportHandler(services.NewSupportService(store))
	userService := services.NewUserService(store)
	users := handlers.NewUserHandler(userService)
	authorizer := services.NewAuthorizer(store)
	files, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		return nil, err
	}
	projectService := services.NewProjectService(store, authorizer, files)
	taskService := services.NewTaskService(store, authorizer, files)
	projects := handlers.NewProjectHandler(projectService, userService)
	tasks := handlers.NewTaskHandler(taskService)
	dashboard := handlers.NewDashboardHandler(services.NewDashboardService(store, authorizer, projectService, taskService))
	comments := handlers.NewCommentHandler(services.NewCommentService(store, authorizer))
	notifications := handlers.NewNotificationHandler(services.NewNotificationService(store))
	audit := handlers.NewAuditHandler(services.NewAuditService(store, authorizer))
	attachments := handlers.NewAttachmentHandler(services.NewAttachmentService(store, authorizer, files, settingsService))
	permissions := handlers.NewPermissionHandler(services.NewPermissionService(store))
	account := handlers.NewAccountHandler(services.NewAccountService(store, secrets), authService)

	// Interactive API documentation. Production does not need to publish it.
	if cfg.AppEnv != config.EnvProduction {
		router.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))
	}

	// Every route lives under /api/v1, so a future v2 can exist next to it.
	api := router.Group("/api/v1")

	// Public: no login needed.
	api.GET("/health", health.Live)
	api.GET("/health/ready", health.Ready)
	api.POST("/auth/login", auth.Login)
	api.POST("/auth/recover", account.Recover)
	api.GET("/public/info", platformPages.PublicInfo)

	// Everything registered on "protected" needs a valid token.
	protected := api.Group("", middleware.Authenticate(authService))
	protected.POST("/auth/logout", auth.Logout)
	protected.GET("/auth/me", auth.Me)
	protected.PUT("/auth/me", account.UpdateMe)
	protected.POST("/auth/recovery-code",
		middleware.RequireRole(domain.RoleSuperAdmin, domain.RoleOrgAdmin), account.CreateRecoveryCode)
	administrators := middleware.RequireRole(domain.RoleSuperAdmin, domain.RoleOrgAdmin)
	protected.POST("/auth/2fa/setup", administrators, account.SetupTwoFactor)
	protected.POST("/auth/2fa/enable", administrators, account.EnableTwoFactor)
	// Not limited by role: somebody who stopped being an administrator may switch it off.
	protected.POST("/auth/2fa/disable", account.DisableTwoFactor)
	protected.POST("/auth/change-password", account.ChangePassword)

	// Alerts belong to one person, so the Super Admin has them too.
	protected.GET("/notifications", notifications.List)
	protected.GET("/notifications/unread-count", notifications.UnreadCount)
	protected.POST("/notifications/read-all", notifications.MarkAllRead)
	protected.POST("/notifications/:id/read", notifications.MarkRead)

	// Platform area: only the Super Admin.
	platform := protected.Group("/platform", middleware.RequireRole(domain.RoleSuperAdmin))
	platform.GET("/tenants/totals", platformPages.Totals)
	platform.GET("/tenants", platformPages.ListTenants)
	platform.POST("/tenants", platformPages.RegisterTenant)
	platform.PATCH("/tenants/:id/status", platformPages.SetTenantStatus)
	platform.GET("/settings", platformPages.GetSettings)
	platform.PUT("/settings", platformPages.UpdateSettings)
	platform.GET("/activity", platformPages.Activity)
	platform.GET("/support-access", support.ListOwn)
	platform.POST("/support-access", support.Request)
	platform.POST("/support-access/:id/end", support.End)
	platform.GET("/support-access/:id/workspace", support.View)

	// Tenant area: only members of an organization, limited to their own data.
	tenantArea := protected.Group("", middleware.RequireTenant())
	tenantArea.GET("/organization", tenants.Current)

	// Projects. Who may see and change what is decided by the project service.
	tenantArea.GET("/projects", projects.List)
	tenantArea.POST("/projects", projects.Create)
	tenantArea.GET("/projects/:id", projects.Get)
	tenantArea.PUT("/projects/:id", projects.Update)
	tenantArea.DELETE("/projects/:id", projects.Delete)
	tenantArea.POST("/projects/:id/members", projects.AddMember)
	tenantArea.DELETE("/projects/:id/members/:userId", projects.RemoveMember)
	tenantArea.GET("/people", projects.People)

	// Tasks. A task is visible to everybody who can see its project.
	tenantArea.GET("/tasks", tasks.List)
	tenantArea.POST("/tasks", tasks.Create)
	tenantArea.GET("/tasks/:id", tasks.Get)
	tenantArea.PUT("/tasks/:id", tasks.Update)
	tenantArea.PATCH("/tasks/:id/status", tasks.ChangeStatus)
	tenantArea.DELETE("/tasks/:id", tasks.Delete)

	tenantArea.GET("/dashboard", dashboard.Get)

	// Alerts of the logged-in user, and the history of the organization.
	tenantArea.GET("/audit-logs", audit.List)

	// Comments and files on tasks. They can be seen by everybody who can see the task.
	tenantArea.GET("/tasks/:id/comments", comments.List)
	tenantArea.POST("/tasks/:id/comments", comments.Create)
	tenantArea.PUT("/comments/:id", comments.Update)
	tenantArea.DELETE("/comments/:id", comments.Delete)
	tenantArea.GET("/tasks/:id/attachments", attachments.List)
	tenantArea.POST("/tasks/:id/attachments", attachments.Upload)
	tenantArea.GET("/attachments/:id/download", attachments.Download)
	tenantArea.DELETE("/attachments/:id", attachments.Delete)

	// Only the Organization Admin.
	orgAdmin := tenantArea.Group("", middleware.RequireRole(domain.RoleOrgAdmin))
	orgAdmin.PUT("/organization", tenants.Update)
	orgAdmin.GET("/users", users.List)
	orgAdmin.POST("/users", users.Create)
	orgAdmin.PUT("/users/:id", users.Update)
	orgAdmin.PATCH("/users/:id/status", users.SetStatus)
	orgAdmin.POST("/users/:id/password", users.ResetPassword)
	orgAdmin.GET("/permissions", permissions.Get)
	orgAdmin.PUT("/permissions/:role", permissions.Set)
	orgAdmin.GET("/support-access", support.ListForTenant)
	orgAdmin.POST("/support-access/:id/approve", support.Approve)
	orgAdmin.POST("/support-access/:id/reject", support.Reject)
	orgAdmin.POST("/support-access/:id/revoke", support.Revoke)

	return router, nil
}
