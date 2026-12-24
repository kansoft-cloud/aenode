package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/kansoft-cloud/aenode/internal/config"
	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/discovery"
	"github.com/kansoft-cloud/aenode/internal/logger"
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
	sysmetrics "github.com/kansoft-cloud/aenode/internal/modules/system/metrics"
	sysupdate "github.com/kansoft-cloud/aenode/internal/modules/system/update"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/kansoft-cloud/aenode/internal/modules/zone"
	"github.com/kansoft-cloud/aenode/internal/platform/daemon"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/platform/pki"
	"github.com/kansoft-cloud/aenode/internal/updater"
	"github.com/kansoft-cloud/aenode/internal/version"
	transporthttp "github.com/kansoft-cloud/aenode/internal/transport/http"
	transportmqtt "github.com/kansoft-cloud/aenode/internal/transport/mqtt"
	"github.com/kansoft-cloud/aenode/internal/transport/tunnel"
	transportws "github.com/kansoft-cloud/aenode/internal/transport/websocket"
	"github.com/google/uuid"
)

type serverExitAction int

const (
	actionExit serverExitAction = iota
	actionRestartInProcess
	actionRestartNewBinary
)

func main() {
	if handled, err := daemon.HandleCLI(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if exePath, err := updater.ResolveExecutable(); err == nil {
		updater.CleanupOldBinary(exePath)
	}

	for {
		action := runServer()
		switch action {
		case actionRestartInProcess:
			continue
		case actionRestartNewBinary:
			if daemon.IsSupervisedService() {
				return
			}
			exePath, err := updater.ResolveExecutable()
			if err != nil {
				fmt.Fprintf(os.Stderr, "resolve executable for restart failed: %v\n", err)
				os.Exit(1)
			}
			if err := daemon.ReexecNewBinary(exePath); err != nil {
				fmt.Fprintf(os.Stderr, "reexec new binary failed: %v\n", err)
				os.Exit(1)
			}
			return
		default:
			return
		}
	}
}

func runServer() serverExitAction {
	cfg := config.Load()

	// 1. Logger with ANSI colored terminal & daily rotating file
	log, cleanupLogger, err := logger.Setup(cfg.LogDir(), cfg.LogRetentionDays)
	if err != nil {
		fmt.Printf("setup logger failed: %v\n", err)
		os.Exit(1)
	}
	defer cleanupLogger()

	log.Info("starting node server",
		"component", "main",
		"version", version.Current(),
		"port", cfg.Port,
		"data_dir", cfg.DataDir,
		"db_path", cfg.DBPath(),
	)

	if applied, err := backup.ApplyPendingRestore(cfg.DBPath()); err != nil {
		log.Error("apply pending backup restore failed", "component", "backup", "error", err)
	} else if applied {
		log.Info("applied pending backup restore", "component", "backup", "db_path", cfg.DBPath())
	}

	// 2. Database
	db, err := database.Open(cfg.DBPath())
	if err != nil {
		log.Error("open database failed", "component", "main", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// 3. Seed initial admin
	if err := database.SeedInitialAdmin(db, cfg.AdminDefaultUsername, cfg.AdminDefaultPassword); err != nil {
		log.Error("seed initial admin failed", "component", "main", "error", err)
		os.Exit(1)
	}
	log.Info("database initialized and initial admin verified", "component", "database")

	// 4. Resolve persistent server_id
	generatedID, _ := uuid.NewV7()
	serverID, err := database.GetOrSetSetting(db, "server_id", generatedID.String())
	if err != nil {
		log.Warn("failed to persist server_id in db, using generated id", "component", "main", "error", err)
		cfg.ServerID = generatedID.String()
	} else {
		cfg.ServerID = serverID
	}
	log.Info("node identity configured", "component", "main", "name", cfg.NodeName, "server_id", cfg.ServerID)

	// 5. PKI Root CA
	pkiDir := filepath.Join(cfg.DataDir, "pki")
	ca, err := pki.NewCA(pkiDir)
	if err != nil {
		log.Error("init pki root ca failed", "component", "main", "error", err)
		os.Exit(1)
	}
	log.Info("pki root ca initialized", "component", "pki", "dir", pkiDir)

	// 6. In-memory pairing handshake store & EventBus
	pairingStore := controller.NewPairingStore()
	defer pairingStore.Close()
	bus := eventbus.New()

	// 7. Repositories
	roleRepo := role.NewRepository(db)
	userRepo := user.NewRepository(db)
	zoneRepo := zone.NewRepository(db)
	controllerRepo := controller.NewRepository(db)
	apiKeyRepo := apikey.NewRepository(db)
	pointRepo := iopoint.NewRepository(db)
	deviceRepo := device.NewRepository(db)
	operationRepo := operation.NewRepository(db)
	autoRepo := automation.NewRepository(db)
	actRepo := activitylog.NewRepository(db)
	auditRepo := auditlog.NewRepository(db)

	// 8. Runtime Stores & Services
	pointStore := iopoint.NewRuntimeStore(pointRepo, bus)
	pointStore.StartFlushWorker(1500 * time.Millisecond)
	defer pointStore.Close()

	// Activity History (direct or buffered writer)
	var actWriter activitylog.LogWriter
	if cfg.ActivityStorageMode == "buffered" {
		actWriter = activitylog.NewBufferedWriter(actRepo, activitylog.BufferedWriterConfig{
			FlushInterval: time.Duration(cfg.ActivityFlushIntervalSec) * time.Second,
			BatchSize:     cfg.ActivityBatchSize,
			Capacity:      cfg.ActivityBufferCapacity,
		}, log)
	} else {
		actWriter = activitylog.NewDirectWriter(actRepo)
	}
	defer actWriter.Close()

	actSvc := activitylog.NewService(actRepo, actWriter, cfg.ActivityRetentionDays, log)
	defer actSvc.Close()

	auditSvc := auditlog.NewService(auditRepo, cfg.AuditRetentionDays, log)
	defer auditSvc.Close()

	roleSvc := role.NewService(roleRepo)
	userSvc := user.NewService(userRepo, roleRepo, cfg.AdminDefaultUsername)
	authSvc := auth.NewService(userRepo, cfg.JWTSecret)
	zoneSvc := zone.NewService(zoneRepo)
	apiKeySvc := apikey.NewService(apiKeyRepo)
	controllerSvc := controller.NewService(controllerRepo, zoneRepo, pairingStore, ca, apiKeySvc)
	controllerSvc.SetBoardProfilesDir(cfg.DataDir)
	pointSvc := iopoint.NewService(pointRepo, controllerRepo, pointStore, bus)
	pointSvc.SetActivityRecorder(actSvc)
	deviceSvc := device.NewService(deviceRepo, zoneRepo, pointRepo, pointStore)
	operationSvc := operation.NewService(operationRepo, pointStore)

	// Automation Engine, Scenes & Service
	devResolver := &deviceTargetAdapter{svc: deviceSvc}
	autoActions := automation.NewActionRegistry()
	autoActions.Register(automation.NewIOWriteActionHandler(pointSvc))
	autoActions.Register(automation.NewDeviceControlActionHandler(pointSvc, devResolver))
	autoActions.Register(automation.NewDelayActionHandler())
	autoActions.Register(automation.NewWaitForConditionActionHandler(pointStore, bus))

	sceneRepo := automation.NewSceneRepository(db)
	sceneRunner := automation.NewSceneRunner(sceneRepo, autoActions, bus, 5)
	sceneRunner.SetActivityRecorder(actSvc)
	autoActions.Register(automation.NewRunSceneActionHandler(sceneRepo, sceneRunner))
	autoActions.Register(automation.NewStopSceneActionHandler(sceneRunner))

	controllerTelemetryStore := controller.NewTelemetryStore()
	controllerNetworkMetrics := controller.NewNetworkMetricsStore()
	startupGate := automation.NewStartupGate(
		time.Duration(cfg.StartupControllerWaitTimeoutSec)*time.Second,
		bus,
		func(controllerID string) bool {
			_, ok := controllerTelemetryStore.Get(controllerID)
			return ok
		},
		func(pointID string) string {
			if st, ok := pointStore.GetState(pointID); ok && st.ControllerID != "" {
				return st.ControllerID
			}
			if pt, err := pointRepo.GetByID(context.Background(), pointID); err == nil && pt != nil {
				return pt.ControllerID
			}
			return ""
		},
		devResolver,
		sceneRepo,
	)

	autoEngine := automation.NewEngine(pointStore, autoActions, bus, automation.EngineConfig{
		MaxWorkers: 4,
		QueueSize:  1024,
		MaxDepth:   5,
	})
	autoEngine.SetDeviceResolver(devResolver)
	autoEngine.SetActivityRecorder(actSvc)
	autoEngine.SetValueLabelResolver(iopoint.ResolveValueLabel)
	autoEngine.SetStartupGate(startupGate)
	sceneRunner.SetStartupGate(startupGate)
	sceneRunner.SetValueLabelResolver(iopoint.ResolveValueLabel)
	autoEngineCtx, autoEngineCancel := context.WithCancel(context.Background())
	defer autoEngineCancel()
	startupGate.Start(autoEngineCtx)
	defer startupGate.Stop()

	pointMetaResolver := func(ctx context.Context, pointID string) (string, string, bool) {
		pt, err := pointRepo.GetByID(ctx, pointID)
		if err != nil || pt == nil {
			return "", "", false
		}
		return pt.Role, pt.DataType, true
	}

	autoSvc := automation.NewService(autoRepo, autoEngine)
	autoSvc.SetStartupGate(startupGate)
	autoSvc.SetConditionPointResolvers(devResolver, pointMetaResolver)
	deviceSvc.SetUsageChecker(automation.NewDeviceUsageChecker(db))
	deviceSvc.SetOnDeviceChanged(func(ctx context.Context) {
		_ = autoSvc.ReloadSnapshot(ctx)
	})
	autoEngine.SetSaveScheduleStateCallback(func(autoID string, states map[string]string) {
		if err := autoRepo.UpdateScheduleStates(context.Background(), autoID, states); err != nil {
			log.Warn("save schedule state failed", "component", "automation", "automation_id", autoID, "error", err)
		}
	})
	autoEngine.SetDisableAutomationCallback(func(autoID string) {
		if err := autoRepo.SetEnabled(context.Background(), autoID, false); err != nil {
			log.Warn("disable one-shot automation failed", "component", "automation", "automation_id", autoID, "error", err)
		} else {
			_ = autoSvc.ReloadSnapshot(context.Background())
			log.Info("disabled one-shot automation after firing", "component", "automation", "automation_id", autoID)
		}
	})

	if err := autoSvc.ReloadSnapshot(context.Background()); err != nil {
		log.Warn("load automations into memory failed", "component", "main", "error", err)
	} else {
		log.Info("loaded automations into memory", "component", "main")
		autoSvc.ReconcileSchedulesOnBoot(context.Background())
	}

	autoEngine.Start(autoEngineCtx)
	defer autoEngine.Stop()

	sceneSvc := automation.NewSceneService(sceneRepo, sceneRunner)
	sceneSvc.SetActivityReader(actRepo)
	sceneSvc.SetConditionPointResolvers(devResolver, pointMetaResolver)

	// Resume interrupted scenes on reboot if configured
	go func() {
		if err := sceneRunner.ResumeRunningScenes(context.Background()); err != nil {
			log.Warn("resume running scenes on reboot failed", "component", "automation", "error", err)
		}
	}()

	// 9. Handlers
	roleHandler := role.NewHandler(roleSvc)
	userHandler := user.NewHandler(userSvc)
	authHandler := auth.NewHandler(authSvc)
	zoneHandler := zone.NewHandler(zoneSvc)
	controllerHandler := controller.NewHandler(controllerSvc)
	pointHandler := iopoint.NewHandler(pointSvc)
	deviceHandler := device.NewHandler(deviceSvc)
	operationHandler := operation.NewHandler(operationSvc)
	autoHandler := automation.NewHandler(autoSvc)
	sceneHandler := automation.NewSceneHandler(sceneSvc)
	actHandler := activitylog.NewHandler(actSvc)
	auditHandler := auditlog.NewHandler(auditSvc)
	authHandler.SetAuditRecorder(auditSvc)
	userHandler.SetAuditRecorder(auditSvc)

	// 10. WebSocket Hub
	wsHub := transportws.NewHub(bus, log)
	defer wsHub.Close()
	wsHandler := transportws.NewHandler(wsHub, cfg.JWTSecret, userRepo)

	// 10b. System Metrics & Health Monitoring
	metricsCollector := sysmetrics.NewCollector(cfg.DataDir, cfg.DBPath())
	metricsEvaluator := sysmetrics.NewEvaluator()
	metricsSvc := sysmetrics.NewService(metricsCollector, metricsEvaluator, bus, wsHub, log)
	snapProvider := transportws.NewSnapshotProvider(metricsSvc, controllerRepo, pointStore, controllerTelemetryStore)
	wsHub.SetSnapshotProvider(snapProvider)
	metricsCtx, metricsCancel := context.WithCancel(context.Background())
	defer metricsCancel()
	go metricsSvc.Start(metricsCtx)
	metricsHandler := sysmetrics.NewHandler(metricsSvc)
	overviewSvc := overview.NewService(db, metricsSvc)
	overviewSvc.SetNetworkMetricsProvider(controllerNetworkMetrics)
	overviewHandler := overview.NewHandler(overviewSvc)

	// Reset all controllers online status on startup
	if err := controllerRepo.ResetAllOnlineStatus(context.Background()); err != nil {
		log.Warn("reset controller online status on startup failed", "component", "main", "error", err)
	} else {
		log.Info("reset all controllers online status on startup", "component", "main")
	}

	// 11. Presence Worker & MQTT Broker (Mochi MQTT v2)
	presenceWorker := controller.NewPresenceWorker(controllerRepo, bus, 10*time.Second, log)
	presenceWorker.SetTelemetryStore(controllerTelemetryStore)
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()
	go presenceWorker.Start(workerCtx)
	defer presenceWorker.Stop()

	mqttBroker := transportmqtt.NewBroker(transportmqtt.Config{
		ServerID:      cfg.ServerID,
		TCPPort:       cfg.MQTTPort,
		TLSPort:       cfg.MQTTTLSPort,
		AdminUsername: cfg.MQTTAdminUsername,
		AdminPassword: cfg.MQTTAdminPassword,
	}, controllerRepo, bus, ca, presenceWorker, log)
	mqttBroker.SetTelemetryStore(controllerTelemetryStore)
	mqttBroker.SetNetworkMetricsStore(controllerNetworkMetrics)
	controllerNetworkMetrics.SetSimulationChecker(mqttBroker.IsSimulating)
	controllerNetworkMetrics.SetEventPublisher(bus, wsHub)
	controllerHandler.SetNetworkMetricsStore(controllerNetworkMetrics)
	snapProvider.SetNetworkMetricsStore(controllerNetworkMetrics)
	go controllerNetworkMetrics.Start(workerCtx)
	if err := mqttBroker.Start(); err != nil {
		log.Error("start mqtt broker failed", "component", "main", "error", err)
		os.Exit(1)
	}
	defer mqttBroker.Close()
	controllerSvc.SetUnpairDispatcher(mqttBroker)
	controllerSvc.SetConfigApplyDispatcher(mqttBroker)
	controllerSvc.SetFirmwareDispatcher(mqttBroker)
	controllerSvc.SetTestModeDispatcher(mqttBroker)
	controllerSvc.SetSimulationManager(mqttBroker)
	controllerSvc.SetPresenceWorker(presenceWorker)
	controllerSvc.SetBus(bus)
	controllerSvc.SetServerID(cfg.ServerID)
	mqttBroker.SetPointIngester(pointStore)
	pointSvc.SetCommandDispatcher(mqttBroker)
	pointSvc.SetSimulationInjector(mqttBroker)
	if err := mqttBroker.StartAllSimulators(context.Background()); err != nil {
		log.Warn("start simulated controllers failed", "component", "main", "error", err)
	}

	// 12. Cloud Reverse Tunnel & Cloud Config Service
	cloudUnlinked, _ := database.GetSetting(db, "cloud_unlinked")
	var cloudURL, cloudToken string
	if cloudUnlinked != "true" {
		cloudURL = cfg.CloudURL
		if cloudURL == "" && !cfg.CloudDisabled {
			cloudURL, _ = database.GetSetting(db, "cloud_tunnel_url")
		} else if cloudURL != "" {
			_ = database.SetSetting(db, "cloud_tunnel_url", cfg.CloudURL)
		}
		cloudToken = cfg.CloudNodeToken
		if cloudToken == "" && !cfg.CloudDisabled {
			cloudToken, _ = database.GetSetting(db, "cloud_node_token")
		} else if cloudToken != "" {
			_ = database.SetSetting(db, "cloud_node_token", cfg.CloudNodeToken)
		}
	}

	tunnelClient := tunnel.NewClient(tunnel.Config{
		CloudURL:    cloudURL,
		ServerID:    cfg.ServerID,
		NodeName:    cfg.NodeName,
		NodeToken:   cloudToken,
		TLSInsecure: cfg.CloudTLSInsecure,
	}, nil, log)

	if !cfg.CloudDisabled {
		tunnelClient.SetFallbackConfigProvider(func() (string, string) {
			dbURL, _ := database.GetSetting(db, "cloud_tunnel_url")
			dbToken, _ := database.GetSetting(db, "cloud_node_token")
			return dbURL, dbToken
		})
	}

	tunnelClient.SetOnConnectedStatus(func(connected bool, publicURL, nodeCode, nodeName string) {
		if !connected {
			publicURL, nodeCode, nodeName = "", "", ""
		}
		_ = database.SetSetting(db, "cloud_public_url", publicURL)
		_ = database.SetSetting(db, "cloud_node_code", nodeCode)
		_ = database.SetSetting(db, "cloud_node_name", nodeName)
	})

	tunnelClient.SetTelemetryProvider(func() []byte {
		return tunnel.BuildTelemetrySnapshot(metricsSvc, controllerSvc)
	})

	pushToTunnel := func(evt eventbus.Event) {
		tunnelClient.PushEvent(evt.Topic, evt.Payload)
	}
	bus.Subscribe("controller.status", pushToTunnel)
	bus.Subscribe("controller.unpaired", pushToTunnel)
	bus.Subscribe("iopoint.state", pushToTunnel)

	cloudService := cloud.NewService(db, tunnelClient, cfg.CloudURL, cfg.CloudNodeToken)
	cloudHandler := cloud.NewHandler(cloudService)

	tunnelClient.SetPingDemandChecker(func() bool {
		return wsHub.HasSubscribers("system.cloud")
	})
	tunnelClient.SetOnStatusChanged(func(_ tunnel.StatusSnapshot) {
		bus.Publish("system.cloud", cloudService.GetPublicStatus(context.Background()))
	})
	overviewSvc.SetCloudStatusProvider(overviewCloudAdapter{svc: cloudService})
	snapProvider.SetCloudStatusProvider(func(ctx context.Context) any {
		return cloudService.GetPublicStatus(ctx)
	})

	backupSvc := backup.NewService(db, cfg.ServerID, cfg.DataDir)
	backupSvc.SetDBPath(cfg.DBPath())
	restartCh := make(chan struct{}, 1)
	backupSvc.SetRestartFn(func() {
		log.Info("scheduling server restart after backup restore", "component", "backup")
		go func() {
			time.Sleep(time.Second)
			select {
			case restartCh <- struct{}{}:
			default:
			}
		}()
	})
	backupHandler := backup.NewHandler(backupSvc)

	backupWorker := backup.NewWorker(backupSvc, db, log)
	backupWorker.SetAuditRecorder(auditSvc)
	backupHandler.SetWorker(backupWorker)
	backupHandler.SetAuditRecorder(auditSvc)
	cloudService.SetOnConfigChanged(backupWorker.ResetCloudState)
	backupWorker.SetCloudConfigProvider(func() (string, string) {
		if unlinked, _ := database.GetSetting(db, "cloud_unlinked"); unlinked == "true" {
			return "", ""
		}
		if tunnelClient != nil {
			u, t := tunnelClient.GetActiveConfig()
			if u != "" && t != "" {
				return u, t
			}
		}
		return cfg.CloudURL, cfg.CloudNodeToken
	})
	backupWorker.Start()
	defer backupWorker.Stop()

	updateRestartCh := make(chan struct{}, 1)
	updateSvc := sysupdate.NewService(updater.NewClient(), bus, log, func() {
		log.Info("scheduling server restart after system update", "component", "system_update")
		select {
		case updateRestartCh <- struct{}{}:
		default:
		}
	})
	updateHandler := sysupdate.NewHandler(updateSvc)
	updateHandler.SetAuditRecorder(auditSvc)

	// 13. Router
	cloudTokenVerifier := func(tokenHash string) bool {
		if tokenHash == "" {
			return false
		}
		if unlinked, _ := database.GetSetting(db, "cloud_unlinked"); unlinked == "true" {
			return false
		}
		var tokens []string
		if tunnelClient != nil {
			if _, t := tunnelClient.GetActiveConfig(); t != "" {
				tokens = append(tokens, t)
			}
		}
		if cfg.CloudNodeToken != "" {
			tokens = append(tokens, cfg.CloudNodeToken)
		}
		if dbToken, _ := database.GetSetting(db, "cloud_node_token"); dbToken != "" {
			tokens = append(tokens, dbToken)
		}
		for _, t := range tokens {
			h := sha256.Sum256([]byte(strings.TrimSpace(t)))
			if subtle.ConstantTimeCompare([]byte(tokenHash), []byte(hex.EncodeToString(h[:]))) == 1 {
				return true
			}
		}
		return false
	}

	router := transporthttp.NewRouter(transporthttp.RouterConfig{
		JWTSecret:                cfg.JWTSecret,
		NodeName:                 cfg.NodeName,
		ServerID:                 cfg.ServerID,
		ControllerNetworkMetrics: controllerNetworkMetrics,
		UserRepo:             userRepo,
		APIKeyRepo:           apiKeyRepo,
		AuthHandler:          authHandler,
		UserHandler:          userHandler,
		RoleHandler:          roleHandler,
		ZoneHandler:          zoneHandler,
		ControllerHandler:    controllerHandler,
		IOPointHandler:       pointHandler,
		DeviceHandler:        deviceHandler,
		OperationHandler:     operationHandler,
		AutomationHandler:    autoHandler,
		SceneHandler:         sceneHandler,
		ActivityLogHandler:   actHandler,
		AuditLogHandler:      auditHandler,
		AuditService:         auditSvc,
		SystemMetricsHandler: metricsHandler,
		CloudConfigHandler:   cloudHandler,
		BackupHandler:        backupHandler,
		SystemUpdateHandler:  updateHandler,
		OverviewHandler:      overviewHandler,
		WSHandler:            wsHandler,
		CloudTokenVerifier:   cloudTokenVerifier,
	})

	tunnelClient.SetRouter(router)

	tunnelCtx, tunnelCancel := context.WithCancel(context.Background())
	defer tunnelCancel()
	if cfg.CloudDisabled {
		log.Info("cloud connection disabled (CLOUD_URL is empty)", "component", "tunnel_client")
	} else {
		go tunnelClient.Start(tunnelCtx)
	}

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 9. LAN Discovery Service (UDP broadcast + mDNS dnssd)
	discoveryCtx, discoveryCancel := context.WithCancel(context.Background())
	defer discoveryCancel()
	var discoveryDone chan struct{}

	if cfg.DiscoveryEnabled {
		discServer := discovery.NewServer(discovery.Config{
			NodeName:    cfg.NodeName,
			ServerID:    cfg.ServerID,
			HTTPPort:    cfg.HTTPPortInt(),
			UDPPort:     cfg.DiscoveryUDPPort,
			ServiceType: discovery.DefaultServiceType,
			MDNSHost:    cfg.MDNSHost,
			MDNSIfaces:  cfg.MDNSIfaces,
		}, log)

		discoveryDone = make(chan struct{})
		go func() {
			defer close(discoveryDone)
			if err := discServer.Start(discoveryCtx); err != nil && !errors.Is(err, context.Canceled) {
				log.Error("lan discovery error", "component", "discovery", "error", err)
			}
		}()
	}

	// 10. HTTP Server Run & Graceful Shutdown
	serverErrCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "component", "http", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)

	action := actionExit
	select {
	case err := <-serverErrCh:
		log.Error("http server failed", "component", "main", "error", err)
		os.Exit(1)
	case sig := <-quit:
		log.Info("received shutdown signal", "component", "main", "signal", sig.String())
	case <-restartCh:
		log.Info("restarting node server after backup restore", "component", "main")
		action = actionRestartInProcess
	case <-updateRestartCh:
		log.Info("restarting node server after system update", "component", "main")
		action = actionRestartNewBinary
	}

	discoveryCancel()
	if discoveryDone != nil {
		select {
		case <-discoveryDone:
		case <-time.After(2 * time.Second):
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", "component", "main", "error", err)
	} else {
		log.Info("server shutdown completed", "component", "main")
	}

	return action
}

type overviewCloudAdapter struct {
	svc *cloud.Service
}

func (a overviewCloudAdapter) GetOverviewCloud(ctx context.Context) overview.OverviewCloud {
	st := a.svc.GetPublicStatus(ctx)
	return overview.OverviewCloud{
		Status:         st.Status,
		IsConfigured:   st.IsConfigured,
		IsConnected:    st.IsConnected,
		PublicURL:      st.PublicURL,
		NodeCode:       st.NodeCode,
		NodeName:       st.NodeName,
		AuthError:      st.AuthError,
		LatencyMs:      st.LatencyMs,
		LastPingAt:     st.LastPingAt,
		SessionMinutes: st.SessionMinutes,
		URLExpiresAt:   st.URLExpiresAt,
		ServerTime:     st.ServerTime,
	}
}

type deviceTargetAdapter struct {
	svc *device.Service
}

func (a *deviceTargetAdapter) GetDeviceTarget(ctx context.Context, deviceID string) (*automation.DeviceTargetInfo, error) {
	d, err := a.svc.GetDeviceByID(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	info := &automation.DeviceTargetInfo{
		ID:        d.ID,
		Name:      d.Name,
		IsEnabled: d.IsEnabled,
	}
	if d.PrimaryFeedbackIOPointID != nil {
		info.PrimaryFeedbackIOPointID = *d.PrimaryFeedbackIOPointID
	}
	if d.PrimaryCommandIOPointID != nil {
		info.PrimaryCommandIOPointID = *d.PrimaryCommandIOPointID
	}
	return info, nil
}
