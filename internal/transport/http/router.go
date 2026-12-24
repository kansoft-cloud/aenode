package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/modules/apikey"
	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/kansoft-cloud/aenode/internal/modules/auth"
	"github.com/kansoft-cloud/aenode/internal/modules/automation"
	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/modules/device"
	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/modules/operation"
	"github.com/kansoft-cloud/aenode/internal/modules/overview"
	"github.com/kansoft-cloud/aenode/internal/modules/role"
	"github.com/kansoft-cloud/aenode/internal/modules/system/backup"
	"github.com/kansoft-cloud/aenode/internal/modules/system/cloud"
	"github.com/kansoft-cloud/aenode/internal/modules/system/metrics"
	sysupdate "github.com/kansoft-cloud/aenode/internal/modules/system/update"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/kansoft-cloud/aenode/internal/modules/zone"
	"github.com/kansoft-cloud/aenode/internal/version"
	"github.com/kansoft-cloud/aenode/web"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type RouterConfig struct {
	JWTSecret         string
	NodeName          string
	ServerID          string
	UserRepo          user.Repository
	APIKeyRepo        apikey.Repository
	AuthHandler       *auth.Handler
	UserHandler       *user.Handler
	RoleHandler       *role.Handler
	ZoneHandler       *zone.Handler
	ControllerHandler *controller.Handler
	IOPointHandler    *iopoint.Handler
	DeviceHandler     *device.Handler
	OperationHandler  *operation.Handler
	AutomationHandler *automation.Handler
	SceneHandler      *automation.SceneHandler
	ActivityLogHandler       *activitylog.Handler
	AuditLogHandler          *auditlog.Handler
	AuditService             *auditlog.Service
	SystemMetricsHandler     *metrics.Handler
	CloudConfigHandler       *cloud.Handler
	BackupHandler            *backup.Handler
	SystemUpdateHandler      *sysupdate.Handler
	OverviewHandler          *overview.Handler
	WSHandler                http.Handler
	CloudTokenVerifier       middleware.CloudTokenVerifier
	ControllerNetworkMetrics *controller.NetworkMetricsStore
}

func NewRouter(cfg RouterConfig) http.Handler {
	r := chi.NewRouter()

	// Base middlewares
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.CORS)
	r.Use(middleware.RequestLogger)

	startedAt := time.Now().UTC().Format(time.RFC3339Nano)
	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		payload := map[string]any{
			"status":     "ok",
			"name":       cfg.NodeName,
			"service":    "automation-engine",
			"server_id":  cfg.ServerID,
			"version":    version.Current(),
			"started_at": startedAt,
			"time":       time.Now().UTC().Format(time.RFC3339),
		}
		if commit := version.CommitHash(); commit != "" {
			payload["commit"] = commit
		}
		if builtAt := version.BuiltAt(); builtAt != "" {
			payload["build_date"] = builtAt
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(payload)
	}

	// Health check endpoints (for subnet scanner and general monitoring)
	r.Get("/health", healthHandler)

	authMiddleware := middleware.Authenticate(cfg.JWTSecret, cfg.UserRepo, cfg.APIKeyRepo, cfg.CloudTokenVerifier)
	auditMW := middleware.Audit(cfg.AuditService)

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", healthHandler)

		if cfg.WSHandler != nil {
			api.Get("/ws", cfg.WSHandler.ServeHTTP)
		}

		// Auth public routes
		api.Route("/auth", func(authRouter chi.Router) {
			cfg.AuthHandler.RegisterPublicRoutes(authRouter)

			authRouter.Group(func(protected chi.Router) {
				protected.Use(authMiddleware)
				cfg.AuthHandler.RegisterProtectedRoutes(protected)
			})
		})

		// Protected Users API
		api.Route("/users", func(userRouter chi.Router) {
			userRouter.Use(authMiddleware)

			userRouter.With(middleware.RequirePermission("user", "read")).Get("/", cfg.UserHandler.List)
			userRouter.With(middleware.RequirePermission("user", "read")).Get("/{id}", cfg.UserHandler.Get)
			userRouter.With(middleware.RequirePermission("user", "manage")).Post("/", cfg.UserHandler.Create)
			userRouter.With(middleware.RequirePermission("user", "manage")).Put("/{id}", cfg.UserHandler.Update)
			userRouter.With(middleware.RequirePermission("user", "manage")).Put("/{id}/password", cfg.UserHandler.ResetPassword)
			userRouter.With(middleware.RequirePermission("user", "manage")).Delete("/{id}", cfg.UserHandler.Delete)
		})

		// Protected Roles API
		api.Route("/roles", func(roleRouter chi.Router) {
			roleRouter.Use(authMiddleware)
			roleRouter.Use(auditMW)

			roleRouter.With(middleware.RequirePermission("user", "read")).Get("/", cfg.RoleHandler.List)
			roleRouter.With(middleware.RequirePermission("user", "read")).Get("/{id}", cfg.RoleHandler.Get)
			roleRouter.With(middleware.RequirePermission("user", "manage")).Post("/", cfg.RoleHandler.Create)
			roleRouter.With(middleware.RequirePermission("user", "manage")).Put("/{id}", cfg.RoleHandler.Update)
			roleRouter.With(middleware.RequirePermission("user", "manage")).Delete("/{id}", cfg.RoleHandler.Delete)
		})

		// Protected Zones API
		api.Route("/zones", func(zoneRouter chi.Router) {
			zoneRouter.Use(authMiddleware)
			zoneRouter.Use(auditMW)

			zoneRouter.With(middleware.RequirePermission("zone", "read")).Get("/", cfg.ZoneHandler.ListZones)
			zoneRouter.With(middleware.RequirePermission("zone", "read")).Get("/options/parents", cfg.ZoneHandler.ListAvailableParents)
			zoneRouter.With(middleware.RequirePermission("zone", "read")).Get("/order", cfg.ZoneHandler.ListZoneOrder)
			zoneRouter.With(middleware.RequirePermission("zone", "manage")).Put("/order", cfg.ZoneHandler.UpdateZoneOrder)
			zoneRouter.With(middleware.RequirePermission("zone", "read")).Get("/{id}", cfg.ZoneHandler.GetZone)
			zoneRouter.With(middleware.RequirePermission("zone", "manage")).Post("/", cfg.ZoneHandler.CreateZone)
			zoneRouter.With(middleware.RequirePermission("zone", "manage")).Put("/{id}", cfg.ZoneHandler.UpdateZone)
			zoneRouter.With(middleware.RequirePermission("zone", "manage")).Patch("/{id}", cfg.ZoneHandler.UpdateZone)
			zoneRouter.With(middleware.RequirePermission("zone", "manage")).Delete("/{id}", cfg.ZoneHandler.DeleteZone)
		})

		// Protected Zone Types API
		api.Route("/zone-types", func(typeRouter chi.Router) {
			typeRouter.Use(authMiddleware)
			typeRouter.Use(auditMW)

			typeRouter.With(middleware.RequirePermission("zone", "read")).Get("/", cfg.ZoneHandler.ListZoneTypes)
			typeRouter.With(middleware.RequirePermission("zone", "manage")).Put("/order", cfg.ZoneHandler.UpdateZoneTypeOrder)
			typeRouter.With(middleware.RequirePermission("zone", "read")).Get("/{id}", cfg.ZoneHandler.GetZoneType)
			typeRouter.With(middleware.RequirePermission("zone", "manage")).Post("/", cfg.ZoneHandler.CreateZoneType)
			typeRouter.With(middleware.RequirePermission("zone", "manage")).Put("/{id}", cfg.ZoneHandler.UpdateZoneType)
			typeRouter.With(middleware.RequirePermission("zone", "manage")).Patch("/{id}", cfg.ZoneHandler.UpdateZoneType)
			typeRouter.With(middleware.RequirePermission("zone", "manage")).Delete("/{id}", cfg.ZoneHandler.DeleteZoneType)
		})

		// Public controller pairings handshake (ESP32)
		api.Route("/public/controller-pairings", func(pubRouter chi.Router) {
			pubRouter.Get("/verify-status", cfg.ControllerHandler.PublicVerifyPairingStatus)
			pubRouter.Post("/", cfg.ControllerHandler.PublicCreatePairing)
			pubRouter.Post("/{id}/wait", cfg.ControllerHandler.PublicWaitPairing)
			pubRouter.Post("/{id}/issue", cfg.ControllerHandler.PublicIssuePairing)
			pubRouter.Post("/{id}/activate", cfg.ControllerHandler.PublicActivatePairing)
			pubRouter.Delete("/{id}", cfg.ControllerHandler.PublicCancelPairing)
		})

		// Protected Controllers API
		api.Route("/controllers", func(ctrlRouter chi.Router) {
			ctrlRouter.Use(authMiddleware)
			ctrlRouter.Use(auditMW)

			// Pairings management
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/pairings", cfg.ControllerHandler.ListPairings)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Post("/pairings/{id}/approve", cfg.ControllerHandler.ApprovePairing)

			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/", cfg.ControllerHandler.ListControllers)
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/network-metrics", cfg.ControllerHandler.GetAggregateNetworkMetrics)
			ctrlRouter.With(middleware.RequireAnyPermission(
				middleware.Perm("controller", "manage"),
				middleware.Perm("system", "manage"),
			)).Post("/network-metrics/reset", cfg.ControllerHandler.ResetAllNetworkMetrics)
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/order", cfg.ControllerHandler.ListControllerOrder)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Put("/order", cfg.ControllerHandler.UpdateControllerOrder)
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/next-code", cfg.ControllerHandler.GetNextCode)
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/board-profiles", cfg.ControllerHandler.ListBoardProfiles)
			if cfg.ZoneHandler != nil {
				ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/options/zones", cfg.ZoneHandler.ListOptions)
			}
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/{id}", cfg.ControllerHandler.GetController)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Post("/", cfg.ControllerHandler.CreateController)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Put("/{id}", cfg.ControllerHandler.UpdateController)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Patch("/{id}", cfg.ControllerHandler.UpdateController)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Delete("/{id}", cfg.ControllerHandler.DeleteController)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Post("/{id}/disconnect", cfg.ControllerHandler.DisconnectController)
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/{id}/network-metrics", cfg.ControllerHandler.GetNetworkMetrics)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Post("/{id}/network-metrics/reset", cfg.ControllerHandler.ResetNetworkMetrics)

			// Controller Config
			ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/{id}/config", cfg.ControllerHandler.GetConfig)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Post("/{id}/config", cfg.ControllerHandler.SaveConfig)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Post("/{id}/config/apply", cfg.ControllerHandler.ApplyConfig)

			// Controller Runtime Config (ESP32)
			steadyTraffic := middleware.ControllerTrafficMeter(cfg.ControllerNetworkMetrics, true)
			otaTraffic := middleware.ControllerTrafficMeter(cfg.ControllerNetworkMetrics, false)
			ctrlRouter.With(middleware.RequirePermission("controller", "read"), steadyTraffic).Post("/{id}/runtime-config/sync", cfg.ControllerHandler.SyncRuntimeConfig)
			ctrlRouter.With(middleware.RequirePermission("controller", "read"), steadyTraffic).Get("/{id}/runtime-config/current", cfg.ControllerHandler.GetRuntimeConfigCurrent)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage"), steadyTraffic).Post("/{id}/runtime-config/apply-result", cfg.ControllerHandler.ReportRuntimeConfigApplyResult)

			// Controller Firmware Update (Ephemeral Push OTA)
			ctrlRouter.With(middleware.RequirePermission("controller", "manage")).Post("/{id}/firmware", cfg.ControllerHandler.UploadFirmware)
			ctrlRouter.With(middleware.RequirePermission("controller", "read"), otaTraffic).Get("/{id}/firmware/binary", cfg.ControllerHandler.DownloadFirmwareBinary)

			// Controller IO Points
			if cfg.IOPointHandler != nil {
				ctrlRouter.With(middleware.RequirePermission("controller", "read")).Get("/{controllerId}/options/io-points", cfg.IOPointHandler.ListOptionsByController)
				ctrlRouter.Route("/{controllerId}/io-points", func(pRouter chi.Router) {
					pRouter.With(middleware.RequirePermission("controller", "read")).Get("/", cfg.IOPointHandler.ListByController)
					pRouter.With(middleware.RequirePermission("controller", "read")).Get("/order", cfg.IOPointHandler.ListOrderByController)
					pRouter.With(middleware.RequirePermission("controller", "manage")).Put("/order", cfg.IOPointHandler.UpdateOrderByController)
					pRouter.With(middleware.RequirePermission("controller", "read")).Get("/next-code", cfg.IOPointHandler.GetNextCode)
					pRouter.With(middleware.RequirePermission("controller", "manage")).Post("/", cfg.IOPointHandler.Create)
				})
			}
		})

		// Protected IO Points API
		if cfg.IOPointHandler != nil {
			api.Route("/io-points", func(pRouter chi.Router) {
				pRouter.Use(authMiddleware)
				pRouter.Use(auditMW)

				pRouter.With(middleware.RequirePermission("controller", "read")).Get("/", cfg.IOPointHandler.List)
				pRouter.With(middleware.RequirePermission("controller", "read")).Get("/{id}", cfg.IOPointHandler.Get)
				pRouter.With(middleware.RequirePermission("controller", "manage")).Put("/{id}", cfg.IOPointHandler.Update)
				pRouter.With(middleware.RequirePermission("controller", "manage")).Patch("/{id}", cfg.IOPointHandler.Update)
				pRouter.With(middleware.RequirePermission("controller", "manage")).Delete("/{id}", cfg.IOPointHandler.Delete)
				pRouter.With(middleware.RequireAnyPermission(
					middleware.Perm("controller", "operate"),
					middleware.Perm("device", "operate"),
				)).Post("/{id}/write", cfg.IOPointHandler.Write)
				pRouter.With(middleware.RequirePermission("controller", "manage")).Post("/{id}/simulate", cfg.IOPointHandler.Simulate)
			})
		}

		// Protected Controller Types API
		api.Route("/controller-types", func(typeRouter chi.Router) {
			typeRouter.Use(authMiddleware)
			typeRouter.Use(auditMW)

			typeRouter.With(middleware.RequirePermission("controller", "read")).Get("/", cfg.ControllerHandler.ListControllerTypes)
			typeRouter.With(middleware.RequirePermission("controller", "manage")).Put("/order", cfg.ControllerHandler.UpdateControllerTypeOrder)
			typeRouter.With(middleware.RequirePermission("controller", "read")).Get("/{id}", cfg.ControllerHandler.GetControllerType)
			typeRouter.With(middleware.RequirePermission("controller", "manage")).Post("/", cfg.ControllerHandler.CreateControllerType)
			typeRouter.With(middleware.RequirePermission("controller", "manage")).Put("/{id}", cfg.ControllerHandler.UpdateControllerType)
			typeRouter.With(middleware.RequirePermission("controller", "manage")).Patch("/{id}", cfg.ControllerHandler.UpdateControllerType)
			typeRouter.With(middleware.RequirePermission("controller", "manage")).Delete("/{id}", cfg.ControllerHandler.DeleteControllerType)
		})

		// Protected Devices API
		if cfg.DeviceHandler != nil {
			api.Route("/devices", func(devRouter chi.Router) {
				devRouter.Use(authMiddleware)
				devRouter.Use(auditMW)

				devRouter.With(middleware.RequirePermission("device", "read")).Get("/", cfg.DeviceHandler.ListDevices)
				devRouter.With(middleware.RequirePermission("device", "read")).Get("/order", cfg.DeviceHandler.ListDeviceOrder)
				devRouter.With(middleware.RequirePermission("device", "manage")).Put("/order", cfg.DeviceHandler.UpdateDeviceOrder)
				devRouter.With(middleware.RequirePermission("device", "read")).Get("/options/io-points", cfg.DeviceHandler.ListAvailableIOPoints)
				if cfg.ZoneHandler != nil {
					devRouter.With(middleware.RequirePermission("device", "read")).Get("/options/zones", cfg.ZoneHandler.ListOptions)
				}
				devRouter.With(middleware.RequirePermission("device", "read")).Get("/{id}", cfg.DeviceHandler.GetDevice)
				devRouter.With(middleware.RequirePermission("device", "read")).Get("/{id}/io-points", cfg.DeviceHandler.ListDeviceIOPoints)
				devRouter.With(middleware.RequirePermission("device", "read")).Get("/{id}/options/io-points", cfg.DeviceHandler.ListAvailableIOPoints)
				devRouter.With(middleware.RequirePermission("device", "manage")).Post("/", cfg.DeviceHandler.CreateDevice)
				devRouter.With(middleware.RequirePermission("device", "manage")).Put("/{id}", cfg.DeviceHandler.UpdateDevice)
				devRouter.With(middleware.RequirePermission("device", "manage")).Patch("/{id}", cfg.DeviceHandler.UpdateDevice)
				devRouter.With(middleware.RequirePermission("device", "manage")).Delete("/{id}", cfg.DeviceHandler.DeleteDevice)
				devRouter.With(middleware.RequirePermission("device", "manage")).Post("/{id}/attach-io-points", cfg.DeviceHandler.AttachIOPoints)
				devRouter.With(middleware.RequirePermission("device", "manage")).Delete("/{id}/io-points/{point_id}", cfg.DeviceHandler.DetachIOPoint)
			})

			api.Route("/device-types", func(typeRouter chi.Router) {
				typeRouter.Use(authMiddleware)
				typeRouter.Use(auditMW)

				typeRouter.With(middleware.RequirePermission("device", "read")).Get("/", cfg.DeviceHandler.ListDeviceTypes)
				typeRouter.With(middleware.RequirePermission("device", "manage")).Put("/order", cfg.DeviceHandler.UpdateDeviceTypeOrder)
				typeRouter.With(middleware.RequirePermission("device", "read")).Get("/{id}", cfg.DeviceHandler.GetDeviceType)
				typeRouter.With(middleware.RequirePermission("device", "manage")).Post("/", cfg.DeviceHandler.CreateDeviceType)
				typeRouter.With(middleware.RequirePermission("device", "manage")).Put("/{id}", cfg.DeviceHandler.UpdateDeviceType)
				typeRouter.With(middleware.RequirePermission("device", "manage")).Patch("/{id}", cfg.DeviceHandler.UpdateDeviceType)
				typeRouter.With(middleware.RequirePermission("device", "manage")).Delete("/{id}", cfg.DeviceHandler.DeleteDeviceType)
			})
		}

		// Protected Operations API
		if cfg.OperationHandler != nil {
			api.Route("/operations", func(opRouter chi.Router) {
				opRouter.Use(authMiddleware)

				opRouter.With(middleware.RequirePermission("device", "read")).Get("/", cfg.OperationHandler.ListOperations)
			})
		}

		// Protected Automations & Scenes API
		if cfg.AutomationHandler != nil || cfg.SceneHandler != nil {
			if cfg.AutomationHandler != nil {
				api.Route("/automations", func(r chi.Router) {
					r.Use(authMiddleware)
					r.Use(auditMW)
					r.With(middleware.RequirePermission("automation", "read")).Get("/", cfg.AutomationHandler.ListAutomations)
					r.With(middleware.RequirePermission("automation", "read")).Get("/order", cfg.AutomationHandler.ListAutomationOrder)
					r.With(middleware.RequirePermission("automation", "manage")).Put("/order", cfg.AutomationHandler.UpdateAutomationOrder)
					r.With(middleware.RequirePermission("automation", "read")).Get("/{id}", cfg.AutomationHandler.GetAutomation)
					r.With(middleware.RequirePermission("automation", "manage")).Post("/", cfg.AutomationHandler.CreateAutomation)
					r.With(middleware.RequirePermission("automation", "manage")).Put("/{id}", cfg.AutomationHandler.UpdateAutomation)
					r.With(middleware.RequirePermission("automation", "manage")).Patch("/{id}", cfg.AutomationHandler.UpdateAutomation)
					r.With(middleware.RequirePermission("automation", "operate")).Patch("/{id}/toggle", cfg.AutomationHandler.ToggleAutomation)
					r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/trigger", cfg.AutomationHandler.TriggerAutomation)
					r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/stop", cfg.AutomationHandler.StopAutomation)
					r.With(middleware.RequirePermission("automation", "manage")).Delete("/{id}", cfg.AutomationHandler.DeleteAutomation)
				})
			}

			api.Route("/automation", func(autoRouter chi.Router) {
				autoRouter.Use(authMiddleware)
				autoRouter.Use(auditMW)

				if cfg.AutomationHandler != nil {
					autoRouter.With(middleware.RequirePermission("automation", "read")).Get("/startup-status", cfg.AutomationHandler.GetStartupStatus)
					autoRouter.With(middleware.RequirePermission("automation", "read")).Get("/server-time", cfg.AutomationHandler.GetServerTime)

					autoRouter.Route("/logs", func(r chi.Router) {
						r.With(middleware.RequirePermission("automation", "read")).Get("/", cfg.AutomationHandler.ListLogs)
						r.With(middleware.RequirePermission("automation", "manage")).Delete("/", cfg.AutomationHandler.ClearLogs)
					})
				}

				if cfg.IOPointHandler != nil {
					autoRouter.Route("/options/io-points", func(r chi.Router) {
						r.With(middleware.RequirePermission("automation", "read")).Get("/", cfg.IOPointHandler.ListOptions)
						r.With(middleware.RequirePermission("automation", "read")).Get("/{id}", cfg.IOPointHandler.GetOption)
					})
				}

				if cfg.DeviceHandler != nil {
					autoRouter.Route("/options/devices", func(r chi.Router) {
						r.With(middleware.RequirePermission("automation", "read")).Get("/", cfg.DeviceHandler.ListAutomationOptions)
						r.With(middleware.RequirePermission("automation", "read")).Get("/{id}", cfg.DeviceHandler.GetAutomationOption)
					})
				}

				if cfg.SceneHandler != nil {
					autoRouter.With(middleware.RequirePermission("automation", "read")).Get("/options/scenes", cfg.SceneHandler.ListAvailableScenes)
					autoRouter.Route("/scenes", func(r chi.Router) {
						r.With(middleware.RequirePermission("automation", "read")).Get("/", cfg.SceneHandler.ListScenes)
						r.With(middleware.RequirePermission("automation", "read")).Get("/order", cfg.SceneHandler.ListSceneOrder)
						r.With(middleware.RequirePermission("automation", "manage")).Put("/order", cfg.SceneHandler.UpdateSceneOrder)
						r.With(middleware.RequirePermission("automation", "read")).Get("/{id}", cfg.SceneHandler.GetScene)
						r.With(middleware.RequirePermission("automation", "manage")).Post("/", cfg.SceneHandler.CreateScene)
						r.With(middleware.RequirePermission("automation", "manage")).Put("/{id}", cfg.SceneHandler.UpdateScene)
						r.With(middleware.RequirePermission("automation", "manage")).Patch("/{id}", cfg.SceneHandler.UpdateScene)
						r.With(middleware.RequirePermission("automation", "manage")).Delete("/{id}", cfg.SceneHandler.DeleteScene)
						r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/trigger", cfg.SceneHandler.TriggerScene)
						r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/pause", cfg.SceneHandler.PauseScene)
						r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/resume", cfg.SceneHandler.ResumeScene)
						r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/stop", cfg.SceneHandler.StopScene)
						r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/skip-step", cfg.SceneHandler.SkipSceneStep)
						r.With(middleware.RequirePermission("automation", "operate")).Post("/{id}/reset", cfg.SceneHandler.ResetScene)
					})
				}
			})
		}
		// Protected Activity Logs API (Read-only)
		if cfg.ActivityLogHandler != nil {
			api.Route("/activity-logs", func(actRouter chi.Router) {
				actRouter.Use(authMiddleware)
				actRouter.Use(middleware.RequireAnyPermission(
					middleware.Perm("device", "read"),
					middleware.Perm("automation", "read"),
				))
				cfg.ActivityLogHandler.RegisterRoutes(actRouter)
			})
		}

		// Protected System API (Metrics & Audit Logs)
		api.Route("/system", func(sysRouter chi.Router) {
			sysRouter.Use(authMiddleware)
			sysRouter.Use(auditMW)
			if cfg.SystemMetricsHandler != nil {
				sysRouter.With(middleware.RequirePermission("system", "read")).Get("/metrics", cfg.SystemMetricsHandler.GetMetrics)
			}
			if cfg.CloudConfigHandler != nil {
				sysRouter.With(middleware.RequirePermission("system", "read")).Get("/cloud-config", cfg.CloudConfigHandler.GetConfig)
				sysRouter.With(middleware.RequirePermission("system", "manage")).Post("/cloud-config", cfg.CloudConfigHandler.SaveConfig)
				sysRouter.With(middleware.RequirePermission("system", "manage")).Delete("/cloud-config", cfg.CloudConfigHandler.UnlinkConfig)
			}
			if cfg.BackupHandler != nil {
				sysRouter.With(middleware.RequirePermission("system", "read")).Get("/backup/cloud/status", cfg.BackupHandler.CloudStatus)
				sysRouter.With(middleware.RequirePermission("system", "manage")).Put("/backup/cloud/settings", cfg.BackupHandler.UpdateCloudSettings)
				sysRouter.With(middleware.RequirePermission("system", "manage")).Post("/backup/cloud/push", cfg.BackupHandler.CloudPush)
				sysRouter.With(middleware.RequirePermission("system", "manage")).Get("/backup/export", cfg.BackupHandler.Export)
				sysRouter.With(middleware.RequirePermission("system", "manage")).Post("/backup/import", cfg.BackupHandler.Import)
			}
			if cfg.SystemUpdateHandler != nil {
				sysRouter.With(middleware.RequirePermission("system", "read")).Get("/update/status", cfg.SystemUpdateHandler.GetStatus)
				sysRouter.With(middleware.RequirePermission("system", "read")).Post("/update/check", cfg.SystemUpdateHandler.Check)
				sysRouter.With(middleware.RequirePermission("system", "manage")).Post("/update/apply", cfg.SystemUpdateHandler.Apply)
			}
			if cfg.AuditLogHandler != nil {
				sysRouter.Route("/audit-logs", func(auditRouter chi.Router) {
					auditRouter.Use(middleware.RequirePermission("system", "read"))
					cfg.AuditLogHandler.RegisterRoutes(auditRouter)
				})
			}
		})

		// Protected Overview API (Mission Control Dashboard)
		if cfg.OverviewHandler != nil {
			api.Route("/overview", func(overviewRouter chi.Router) {
				overviewRouter.Use(authMiddleware)
				overviewRouter.With(middleware.RequireAnyPermission(
					middleware.Perm("device", "read"),
					middleware.Perm("controller", "read"),
					middleware.Perm("zone", "read"),
					middleware.Perm("system", "read"),
				)).Get("/", cfg.OverviewHandler.GetOverview)
			})
		}
	})

	r.NotFound(newSPAHandler(web.DistFS(), cfg.NodeName))

	return r
}
