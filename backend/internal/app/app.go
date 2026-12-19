package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"go-service-template/internal/errorz"
	"go-service-template/internal/jwt"
	"go-service-template/internal/metrics"
	"go-service-template/internal/models"
	"go-service-template/internal/repository"
	"go-service-template/internal/transport/http/server"
	v1 "go-service-template/internal/transport/http/v1"
	v2 "go-service-template/internal/transport/http/v2"
	"go-service-template/internal/ws"
	swaggerui "go-service-template/pkg/swagger-ui"

	"go-service-template/internal/config"
	"go-service-template/internal/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"

	announcementrepo "go-service-template/internal/repository/announcement"
	balancerepo "go-service-template/internal/repository/balance"
	blockrepo "go-service-template/internal/repository/block"
	dailyrewardrepo "go-service-template/internal/repository/daily_reward"
	hugrepo "go-service-template/internal/repository/hug"
	intimacyrepo "go-service-template/internal/repository/intimacy"
	noterepo "go-service-template/internal/repository/note"
	tokenrepo "go-service-template/internal/repository/token"
	userrepo "go-service-template/internal/repository/user"

	hugservice "go-service-template/internal/service/hug"
	noteservice "go-service-template/internal/service/note"
	userservice "go-service-template/internal/service/user"
	"go-service-template/internal/telegram"

	adminhandler "go-service-template/internal/transport/http/v1/admin"
	hughandler "go-service-template/internal/transport/http/v1/hug"
	userhandler "go-service-template/internal/transport/http/v1/user"

	custommiddleware "go-service-template/internal/transport/http/middleware"
)

type App struct {
	cfg                   *config.Config
	l                     *slog.Logger
	e                     *echo.Echo
	metricsSrv            *http.Server
	dbPool                *pgxpool.Pool
	hub                   *ws.Hub
	stopJobs              context.CancelFunc
	valkey                *redis.Client
	runJobs               func(context.Context) error
	jobCtx                context.Context
	jobsDone              chan struct{}
	workerStatus          *WorkerStatus
	workerTelegramEnabled bool
	healthSrv             *http.Server
}

// New creates and initializes a new instance of App
func New(ctx context.Context, cfg *config.Config, l *slog.Logger) (*App, error) {
	a := &App{
		cfg:          cfg,
		l:            l,
		workerStatus: &WorkerStatus{},
	}

	if err := a.initDB(ctx); err != nil {
		return nil, err
	}

	a.jobCtx, a.stopJobs = context.WithCancel(ctx)
	ready := false
	defer func() {
		if !ready {
			a.stopJobs()
			if a.valkey != nil {
				_ = a.valkey.Close()
			}
			a.dbPool.Close()
		}
	}()
	if cfg.Mode == "all" || cfg.Mode == "migrate" {
		if err := a.migrateDB(); err != nil {
			return nil, err
		}
		if cfg.Mode == "migrate" {
			a.stopJobs()
			a.dbPool.Close()
			ready = true
			return a, nil
		}
	}
	if cfg.Valkey.Addr != "" {
		a.valkey = redis.NewClient(&redis.Options{
			Addr:                  cfg.Valkey.Addr,
			Password:              cfg.Valkey.Password,
			MaxRetries:            -1, // Retrying GETDEL could discard a successful first response.
			ContextTimeoutEnabled: true,
			DialTimeout:           2 * time.Second,
			ReadTimeout:           2 * time.Second,
			WriteTimeout:          2 * time.Second,
		})
		if err := a.valkey.Ping(ctx).Err(); err != nil {
			return nil, fmt.Errorf("connect to Valkey: %w", err)
		}
	}
	if err := a.dbPool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	// Metrics server (separate port, exposes /metrics for Prometheus scraping)
	a.metricsSrv = metrics.Register(a.cfg.MetricsSrv.Addr, a.dbPool)

	jwtManager := jwt.NewManager(
		a.cfg.JWT.Secret,
		time.Duration(a.cfg.JWT.AccessTokenDurationSec)*time.Second,
		time.Duration(a.cfg.JWT.RefreshTokenDurationSec)*time.Second,
	)

	// Repositories
	userRepo := userrepo.New(a.dbPool)
	hugRepo := hugrepo.New(a.dbPool)
	balanceRepo := balancerepo.New(a.dbPool)
	dailyRewardRepo := dailyrewardrepo.New(a.dbPool)
	blockRepoInst := blockrepo.New(a.dbPool)
	refreshTokenRepo := tokenrepo.New(a.dbPool)
	intimacyRepoInst := intimacyrepo.New(a.dbPool)
	announcementRepo := announcementrepo.New(a.dbPool)
	noteRepo := noterepo.New(a.dbPool)

	// Transactor for database transactions
	transactor := repository.NewTransactor(a.dbPool)

	// Services
	userService := userservice.New(
		userRepo,
		jwtManager,
		userservice.WithBalanceRepo(balanceRepo),
		userservice.WithRefreshTokenRepo(refreshTokenRepo),
		userservice.WithTransactor(transactor),
		userservice.WithAnnouncementRepo(announcementRepo),
	)
	hugService := hugservice.New(hugRepo, balanceRepo, dailyRewardRepo, userRepo, blockRepoInst, intimacyRepoInst, jwtManager, transactor)
	noteService := noteservice.New(noteRepo, userRepo)

	// Telegram: client, bot, notifier, link store & login store
	tgClient := telegram.New(a.cfg.Telegram.BotToken)
	userService.SetPasswordMessenger(tgClient, a.cfg.JWT.Secret)
	tgLinkStore := telegram.NewLinkStore(a.valkey)
	tgLoginStore := telegram.NewLoginStore(a.valkey)
	tgBot := telegram.NewBot(tgClient, tgLinkStore, userRepo, hugService, a.l, a.valkey)
	a.workerTelegramEnabled = tgBot.Enabled()
	a.workerStatus.setTelegramRequired(a.workerTelegramEnabled)
	tgNotifier := telegram.NewNotifier(tgClient, tgBot, userRepo, a.l)

	// Telegram link store for user service (generating deep-link tokens)
	userService.SetTelegramLinkStore(tgLinkStore, a.cfg.Telegram.BotUsername)

	// Telegram login: wire login store + service into bot
	tgBot.SetLoginStore(tgLoginStore, userService)

	// WebSocket Hub
	a.hub = ws.NewHub(jwtManager)
	a.hub.ObservationLimit = cfg.Observation.WS
	if a.valkey != nil {
		hugService.ShareCaches(a.valkey)
	}

	hugService.SetHugCompletedCallback(func(ctx context.Context, item *models.HugFeedItem, bonusCoins int32, comment *string) {
		a.hub.Broadcast("hug_completed", hughandler.ToFeedItemDTO(item))
		tgNotifier.NotifyHugCompleted(ctx, item.ID, item.GiverID, item.ReceiverID, item.HugType, bonusCoins, comment)
	})
	hugService.SetHugSuggestionCallback(func(targetUserID uuid.UUID, item *models.PendingHugInboxItem, comment *string) {
		a.hub.SendToUser(targetUserID, "hug_suggestion", hughandler.ToPendingInboxItemDTO(item))
		tgNotifier.NotifyHugSuggestion(context.Background(), targetUserID, item.ID, item.GiverID, item.HugType, comment)
	})
	hugService.SetHugDeclinedCallback(func(targetUserID uuid.UUID, hugID uuid.UUID, receiverID uuid.UUID) {
		a.hub.SendToUser(targetUserID, "hug_declined", map[string]string{"hug_id": hugID.String(), "receiver_id": receiverID.String()})
		go tgNotifier.NotifyHugDeclined(context.Background(), targetUserID, receiverID)
	})
	hugService.SetHugCancelledCallback(func(targetUserID uuid.UUID, hugID uuid.UUID) {
		a.hub.SendToUser(targetUserID, "hug_cancelled", map[string]string{"hug_id": hugID.String()})
	})

	// Broadcast only invalidations. Eligibility and dismissals are evaluated per account.
	userService.SetAnnouncementCallbacks(func() { a.hub.Broadcast("announcement_changed", nil) }, func(id uuid.UUID) { a.hub.SendToUser(id, "announcement_changed", nil) })
	userService.SetPromotionUpdatedCallback(func() {
		a.hub.Broadcast("vips_updated", nil)
	})

	if cfg.Mode != "api" {
		a.runJobs = func(ctx context.Context) error {
			return a.runWorker(ctx, tgBot.Run, []periodicJob{
				{"expire pending hugs", 5 * time.Minute, hugService.ExpirePendingHugs},
				{"apply intimacy decay", time.Hour, hugService.ApplyIntimacyDecay},
				{"clear expired promotions", time.Minute, func(ctx context.Context) error { _, err := userService.ClearExpiredPromotions(ctx); return err }},
			})
		}
	}
	if cfg.Mode == "worker" {
		if err := a.hub.Connect(a.jobCtx, a.valkey, false); err != nil {
			return nil, err
		}
		a.healthSrv = &http.Server{Addr: a.cfg.HttpSrv.Addr, Handler: http.HandlerFunc(a.readinessHandler)}
		ready = true
		return a, nil
	}

	// Handlers
	userHandler := userhandler.New(userService, jwtManager, a.cfg.JWT.CookieSecure)
	userHandler.SetTelegramLoginStore(tgLoginStore, a.cfg.Telegram.BotUsername)
	userHandler.SetTelegramMiniAppBotToken(a.cfg.Telegram.BotToken)
	hugHandler := hughandler.New(hugService, userService)
	adminHandler := adminhandler.New(userService)

	if err := a.initEcho(); err != nil {
		return nil, err
	}

	apiGroup := a.e.Group("/api/v1")

	strictMiddlewares := []v1.StrictMiddlewareFunc{
		custommiddleware.StrictErrorMiddleware,
	}

	strictServer := server.New(userHandler, hugHandler, adminHandler)
	strictHandler := v1.NewStrictHandler(strictServer, strictMiddlewares)

	oapiValidationMiddleware, err := custommiddleware.OpenAPIValidationMiddleware(jwtManager)
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenAPI validation middleware: %w", err)
	}
	apiGroup.Use(oapiValidationMiddleware)
	var observe echo.MiddlewareFunc
	if a.valkey != nil {
		observe = metrics.ObserveRequests(a.jobCtx, a.valkey, cfg.Observation)
		apiGroup.Use(observe)
	}

	v1.RegisterHandlers(apiGroup, strictHandler)

	// v2 API — spec-first like v1: own OpenAPI spec, own codegen-generated
	// strict server, own validation middleware (same JWT authenticator).
	v2Group := a.e.Group("/api/v2")
	v2ValidationMiddleware, err := custommiddleware.OpenAPIV2ValidationMiddleware(jwtManager)
	if err != nil {
		return nil, fmt.Errorf("failed to create v2 OpenAPI validation middleware: %w", err)
	}
	v2Group.Use(v2ValidationMiddleware)
	if observe != nil {
		v2Group.Use(observe)
	}
	v2StrictMiddlewares := []v2.StrictMiddlewareFunc{
		v2.StrictErrorMiddleware,
	}
	v2Strict := v2.NewStrictHandler(v2.New(hugService, userService, noteService), v2StrictMiddlewares)
	v2.RegisterHandlers(v2Group, v2Strict)

	// WebSocket endpoint (outside OpenAPI validation)
	a.e.GET("/api/v1/ws", a.hub.HandleWS)

	if a.valkey != nil {
		if err := a.hub.Connect(a.jobCtx, a.valkey, true); err != nil {
			return nil, err
		}
	}
	a.registerReadiness()
	ready = true
	return a, nil
}

func (a *App) registerReadiness() {
	a.e.GET("/readyz", echo.WrapHandler(http.HandlerFunc(a.readinessHandler)))
}

func (a *App) readinessHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if a.dbPool.Ping(ctx) != nil || (a.valkey != nil && a.valkey.Ping(ctx).Err() != nil) ||
		(a.cfg.Mode == "worker" && !a.workerStatus.Ready()) {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Start performs a start of all functional services
func (a *App) Start(errChan chan<- error) {
	a.l.Info("Starting...")

	// Start metrics server on a separate port
	metrics.StartServer(a.metricsSrv, a.l)

	if a.runJobs != nil {
		a.jobsDone = make(chan struct{})
		go func() {
			defer close(a.jobsDone)
			if err := a.runJobs(a.jobCtx); err != nil && a.jobCtx.Err() == nil {
				errChan <- err
			}
		}()
	}
	if a.e == nil {
		if a.healthSrv != nil {
			go func() {
				if err := a.healthSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					errChan <- err
				}
			}()
		}
		return
	}
	go func() {
		if err := a.e.Start(a.cfg.HttpSrv.Addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()
}

// Stop performs a graceful shutdown for all components
func (a *App) Stop(ctx context.Context) error {
	a.l.Info("[!] Shutting down...")

	// Cancel background jobs first.
	if a.stopJobs != nil {
		a.stopJobs()
	}

	var stopErr error

	if a.e != nil {
		a.l.Info("Stopping http server...")
		if err := a.e.Shutdown(ctx); err != nil {
			stopErr = errors.Join(stopErr, fmt.Errorf("failed to shutdown http server: %w", err))
		}

	}
	if a.healthSrv != nil {
		if err := a.healthSrv.Shutdown(ctx); err != nil {
			stopErr = errors.Join(stopErr, fmt.Errorf("failed to shutdown worker health server: %w", err))
		}
	}
	if a.jobsDone != nil {
		select {
		case <-a.jobsDone:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	a.hub.Close(ctx)
	if a.valkey != nil {
		_ = a.valkey.Close()
	}
	a.l.Info("Stopping metrics server...")
	if err := metrics.StopServer(ctx, a.metricsSrv); err != nil {
		stopErr = errors.Join(stopErr, fmt.Errorf("failed to shutdown metrics server: %w", err))
	}

	a.l.Info("Closing database pool...")
	a.dbPool.Close()

	if stopErr != nil {
		return stopErr
	}

	a.l.Info("Stopped gracefully")
	return nil
}

// initDB sets up PostgreSQL db with properly configured pool settings.
func (a *App) initDB(ctx context.Context) error {
	poolCfg, err := pgxpool.ParseConfig(a.cfg.Postgres.URL)
	if err != nil {
		return fmt.Errorf("failed to parse db config: %w", err)
	}

	poolCfg.MaxConns = a.cfg.Postgres.MaxConns
	poolCfg.MinConns = a.cfg.Postgres.MinConns
	poolCfg.MaxConnLifetime = time.Duration(a.cfg.Postgres.MaxConnLifetime) * time.Second
	poolCfg.MaxConnIdleTime = 5 * time.Minute

	dbPool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return fmt.Errorf("failed to init db connection: %w", err)
	}
	a.dbPool = dbPool
	return nil
}

// migrateDB performs a migration to ensure the schema is up to date
func (a *App) migrateDB() error {
	conn := sql.OpenDB(stdlib.GetConnector(*a.dbPool.Config().ConnConfig))
	defer func() { _ = conn.Close() }()

	return db.Migrate(conn)
}

// initEcho sets up a new Echo instance with logger and CORS
func (a *App) initEcho() error {
	a.e = echo.New()
	if cidr := a.cfg.HttpSrv.TrustedProxyCIDR; cidr != "" {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			return fmt.Errorf("invalid TRUSTED_PROXY_CIDR: %w", err)
		}
		a.e.IPExtractor = echo.ExtractIPFromRealIPHeader(
			echo.TrustLoopback(false), echo.TrustPrivateNet(false),
			echo.TrustLinkLocal(false), echo.TrustIPRange(network),
		)
	}
	a.e.HideBanner = true
	a.e.HidePort = true
	a.e.Pre(middleware.RemoveTrailingSlashWithConfig(middleware.TrailingSlashConfig{
		Skipper: func(c echo.Context) bool {
			return strings.HasPrefix(c.Request().URL.Path, "/api/v1/swagger")
		},
	}))

	// CORS - allow all origins for now
	a.e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: a.cfg.CORS.AllowOrigins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	// Measure the final status after RequestLogger has handled returned errors.
	a.e.Use(metrics.Middleware())
	a.e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		LogRemoteIP: true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error == nil {
				a.l.LogAttrs(context.Background(), slog.LevelInfo, "REQUEST",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("ip", v.RemoteIP),
					slog.String("latency", time.Since(v.StartTime).String()),
				)
			} else {
				a.l.LogAttrs(context.Background(), slog.LevelError, "REQUEST_ERROR",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("ip", v.RemoteIP),
					slog.String("latency", time.Since(v.StartTime).String()),
					slog.String("err", v.Error.Error()),
				)
			}
			return nil
		},
	}))
	a.e.Use(middleware.Recover())
	// Integration tests can disable throttling for loopback requests.
	if os.Getenv("AUTH_RATE_LIMIT_DISABLED") != "true" {
		a.e.Use(custommiddleware.AuthRateLimitMiddleware(a.valkey, rate.Limit(2), 5, map[string]custommiddleware.PathRateLimit{
			// Username check: more lenient (fired on every keystroke with debounce)
			"/api/v1/auth/check-username": {
				Rate:  rate.Limit(5),
				Burst: 10,
				TTL:   5 * time.Minute,
			},
			// Telegram login init: 5 per minute per IP
			"/api/v1/auth/telegram/init": {
				Rate:  rate.Every(12 * time.Second),
				Burst: 5,
				TTL:   1 * time.Minute,
			},
			// Telegram login poll: more lenient (polled every 2 seconds)
			"/api/v1/auth/telegram/poll": {
				Rate:  rate.Limit(2),
				Burst: 5,
				TTL:   5 * time.Minute,
			},
			// Each Mini App launch exchanges initData. Allow 10 quick launches
			// per IP, then replenish one attempt every 6 seconds.
			"/api/v1/auth/telegram/miniapp": {
				Rate:  rate.Every(6 * time.Second),
				Burst: 10,
				TTL:   1 * time.Minute,
			},
		}))
	}

	a.e.GET("/api/v1/openapi.json", func(c echo.Context) error {
		spec, err := v1.GetSwagger()
		if err != nil {
			slog.Error("failed to get swagger spec", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
		}
		return c.JSON(http.StatusOK, spec)
	})

	a.e.GET("/api/v2/openapi.json", func(c echo.Context) error {
		spec, err := v2.GetSwagger()
		if err != nil {
			slog.Error("failed to get v2 swagger spec", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
		}
		return c.JSON(http.StatusOK, spec)
	})

	swaggerUIHandler, err := swaggerui.Handler()
	if err != nil {
		return fmt.Errorf("failed to get swagger ui handler: %w", err)
	}

	uiHandler := http.StripPrefix("/api/v1/swagger", swaggerUIHandler)
	a.e.GET("/api/v1/swagger/*", echo.WrapHandler(uiHandler))
	a.e.GET("/api/v1/swagger", func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/api/v1/swagger/")
	})

	return nil
}
