package main

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/joho/godotenv"
	echojwt "github.com/labstack/echo-jwt"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/robfig/cron/v3"
	stripesdk "github.com/stripe/stripe-go/v82"
	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"myfitnessgoals-api/api/controllers"
	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/services"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/azuread"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/db"
	"myfitnessgoals-api/internal/infrastructure/email"
	"myfitnessgoals-api/internal/infrastructure/firebasehandler"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"
	"myfitnessgoals-api/internal/infrastructure/stripe"
)

// HTTP server timeouts.
//
// For HTTP/1.x, Go arms the WriteTimeout deadline right after the request
// headers are read, so it bounds the ENTIRE request: reading the request body,
// running the handler, and writing the response. The /messages/with-attachment
// and /upload-asset handlers stream the whole uploaded file to object storage
// synchronously inside the handler, so a large chat video (nginx caps bodies at
// client_max_body_size = 200MB) must finish its upload before this deadline or
// Go closes the connection with no response and nginx returns 502.
//
// These are kept in line with nginx proxy_read_timeout/proxy_send_timeout (300s)
// so neither side gives up before the other. ReadHeaderTimeout stays short to
// keep slowloris protection on the request headers.
const (
	serverReadHeaderTimeout = 5 * time.Second
	serverReadTimeout       = 300 * time.Second
	serverWriteTimeout      = 300 * time.Second
	serverIdleTimeout       = 60 * time.Second
)

func main() {
	env := os.Getenv("APP_ENV")
	if env == "local" {
		_ = godotenv.Load()
	}

	// Initialize unified logger from commons (Zap + OTEL bridge)
	logger, loggerCleanup, err := logging.NewUnifiedLogger(logging.Config{
		ServiceName: "api-service",
		Environment: env,
		LogLevel:    os.Getenv("LOG_LEVEL"),
	})
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer loggerCleanup()

	ctx := context.Background()
	logger.InfoContext(ctx, "MyFitnessGoals API starting up",
		zap.String("version", "1.0.0"),
		zap.String("environment", env),
	)

	dbConfig, err := loadDatabaseConfig()
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load database configuration", zap.Error(err))
		panic("Failed to load database configuration: " + err.Error())
	}

	logger.InfoContext(ctx, "Database configuration loaded",
		zap.Bool("query_uses_pool_url", dbConfig.UsesPooledQuery),
		zap.Int("max_idle_conns", dbConfig.MaxIdleConns),
		zap.Int("max_open_conns", dbConfig.MaxOpenConns),
		zap.Duration("conn_max_lifetime", dbConfig.ConnMaxLifetime),
		zap.Duration("conn_max_idle_time", dbConfig.ConnMaxIdleTime),
		zap.Duration("startup_max_wait", dbConfig.StartupMaxWait),
		zap.Duration("retry_initial_backoff", dbConfig.RetryInitialBackoff),
		zap.Duration("retry_max_backoff", dbConfig.RetryMaxBackoff),
	)

	gormConfig := &gorm.Config{}
	if env == "local" {
		gormConfig.Logger = gormlogger.Default.LogMode(gormlogger.Info)
	}

	gormDb, sqlDB, err := openDatabaseWithRetry(ctx, dbConfig, gormConfig, logger)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to connect to database", zap.Error(err))
		panic("Failed to connect to database: " + err.Error())
	}
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			logger.WarnContext(ctx, "Failed to close database connections cleanly", zap.Error(closeErr))
		}
	}()

	sqlDB.SetMaxIdleConns(dbConfig.MaxIdleConns)
	sqlDB.SetMaxOpenConns(dbConfig.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(dbConfig.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(dbConfig.ConnMaxIdleTime)

	logger.InfoContext(ctx, "Successfully connected to database")

	// Infrastructure
	fbc, err := firebasehandler.NewFirebaseClient(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to initialize Firebase client - push notifications unavailable",
			zap.String("component", "firebase"),
			zap.Error(err))
	}

	emailSender := email.NewSender()
	dCache := cache.NewClient()
	uploadSvc, err := CreateUploadService(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to create image upload service", zap.Error(err))
		panic("Failed to create image upload service: " + err.Error())
	}

	// Stripe configuration - validated at startup
	stripeConfig, err := stripe.LoadConfig()
	if err != nil {
		logger.ErrorContext(ctx, "Failed to load Stripe configuration", zap.Error(err))
		panic("Failed to load Stripe configuration: " + err.Error())
	}
	stripesdk.Key = stripeConfig.SecretKey

	// Stripe gateways
	subGateway := stripe.NewSubscriptionGateway(stripeConfig)
	custGateway := stripe.NewCustomerGateway()
	webhookGateway := stripe.NewWebhookGateway(stripeConfig)

	// Database repos
	trainers := db.NewGormTrainerRepository(gormDb, logger)
	clients := db.NewGormClientRepository(gormDb, logger)
	accounts := db.NewAccountRepository(gormDb, logger)
	contracts := db.NewGormTrainingContractRepository(gormDb, logger)
	chats := db.NewGormChatRepository(gormDb, logger)
	messages := db.NewMessageRepository(gormDb, logger)
	exerciseTemplates := db.NewExerciseTemplateRepository(gormDb, logger)
	routines := db.NewRoutineRepository(gormDb, logger)
	programs := db.NewProgramRepository(gormDb, logger)
	workouts := db.NewWorkoutRepository(gormDb, logger)
	exercises := db.NewExerciseRepository(gormDb, logger)
	sets := db.NewSetRepository(gormDb, logger)
	activityLogs := db.NewActivityLogRepository(gormDb, logger)
	subscriptionRepo := db.NewSubscriptionRepository(gormDb, logger)
	paymentRepo := db.NewPaymentRepository(gormDb, logger)
	webhookEventRepo := db.NewWebhookEventRepository(gormDb)
	affiliateRepo := db.NewAffiliateRepository(gormDb, logger)
	referralRepo := db.NewReferralRepository(gormDb, logger)
	dashboardRepo := db.NewGormDashboardRepository(gormDb, logger)
	cleanupRepo := db.NewCleanupRepository(gormDb, logger)
	deletionRepo := db.NewAccountDeletionRepository(gormDb)
	messageKeyBackups := db.NewMessageKeyBackupRepository(gormDb, logger)
	personalRecords := db.NewPersonalRecordRepository(gormDb, logger)
	notificationRepo := db.NewNotificationRepository(gormDb, logger)

	// Portfolio repos
	profileRepo := db.NewGormTrainerProfileRepository(gormDb, logger)
	socialLinkRepo := db.NewGormTrainerSocialLinkRepository(gormDb, logger)
	tagRepo := db.NewGormTrainerTagRepository(gormDb, logger)
	tagAssignRepo := db.NewGormTrainerTagAssignmentRepository(gormDb, logger)
	galleryRepo := db.NewGormTrainerGalleryAssetRepository(gormDb, logger)
	testimonialRepo := db.NewGormTrainerTestimonialRepository(gormDb, logger)
	viewRepo := db.NewGormProfileViewRepository(gormDb, logger)
	slugHistoryRepo := db.NewGormTrainerSlugHistoryRepository(gormDb, logger)
	statsRepo := db.NewGormPortfolioStatsRepository(gormDb, logger)

	// Services
	dashboardCache := services.NewDashboardCache(dCache, logger)
	notificationSvc := services.NewNotification(fbc, accounts, notificationRepo, logger)
	currentSvc := services.NewCurrentUser(accounts, trainers, clients)
	activitySvc := services.NewActivity(activityLogs, logger)
	trainerSvc := services.NewTrainerWithReferrals(trainers, accounts, affiliateRepo, referralRepo, profileRepo, tagAssignRepo, currentSvc, notificationSvc, emailSender, logger)
	analyticsRepo := db.NewAnalyticsRepository(gormDb, logger)
	clientSvc := services.NewClient(clients, accounts, analyticsRepo, notificationSvc, currentSvc, emailSender, logger)
	syncSvc := services.NewSync(trainers, accounts, clients, contracts, chats, messages, currentSvc, exerciseTemplates, routines, programs, workouts, exercises, sets, profileRepo, tagAssignRepo, personalRecords, logger)

	subscriptionService := services.NewSubscriptionService(currentSvc, subGateway, custGateway, webhookGateway, subscriptionRepo, contracts, paymentRepo, webhookEventRepo, referralRepo, accounts, dCache, notificationSvc, logger)
	contractSvc := services.NewTrainingContract(contracts, trainers, clients, currentSvc, notificationSvc, dashboardCache, subscriptionService, logger)
	accountCleanupSvc := services.NewAccountCleanupService(cleanupRepo, subscriptionRepo, deletionRepo, subGateway, uploadSvc, notificationSvc, logger)
	accountSvc := services.NewAuth(accounts, subscriptionRepo, contracts, referralRepo, currentSvc, emailSender, dCache, logger, uploadSvc, accountCleanupSvc)
	// #355: users get in before confirming their email; this service sends,
	// confirms and guards it, and runs the reminder / cleanup jobs.
	emailConfirmationSvc := services.NewEmailConfirmationService(
		accounts, db.NewEmailConfirmationRepository(gormDb, logger), trainers, clients, contracts,
		accountCleanupSvc, emailSender, notificationSvc, currentSvc, logger,
	)
	// NewAuth / NewChat return interfaces; their concrete types carry the setters.
	accountSvc.(*services.AuthService).WithEmailConfirmation(emailConfirmationSvc)
	affiliateSvc := services.NewAffiliateService(currentSvc, affiliateRepo, referralRepo, trainers, notificationSvc, logger)
	chatSvc := services.NewChat(chats, clients, trainers, messages, currentSvc, notificationSvc, logger)
	chatSvc.(*services.ChatService).WithEmailGuard(emailConfirmationSvc)
	notifPublisher := db.NewGormNotificationPublisher(gormDb)
	// The Spaces upload service also hands out direct upload URLs (#325)
	directUploads, _ := uploadSvc.(objectstorage.DirectUploadService)
	messagesSvc := services.NewMessage(chats, currentSvc, messages, clients, trainers, dCache, notificationSvc, uploadSvc, notifPublisher, logger, directUploads)
	userSvc := services.NewUser(currentSvc, accounts, trainers, clients, notificationSvc, logger)
	exerciseTemplateSvc := services.NewExerciseTemplate(exerciseTemplates, notificationSvc, dashboardCache, currentSvc, logger)
	routineSvc := services.NewRoutineService(routines, exerciseTemplates, contracts, notificationSvc, activitySvc, dashboardCache, currentSvc, logger)
	programSvc := services.NewProgramService(programs, routines, contracts, notificationSvc, activitySvc, dashboardCache, currentSvc, logger)
	workoutSvc := services.NewWorkoutService(workouts, exerciseTemplates, contracts, routines, programs, personalRecords, notificationSvc, activitySvc, dashboardCache, currentSvc, logger)
	personalRecordSvc := services.NewPersonalRecordService(personalRecords, currentSvc, logger)
	workoutImportSvc := services.NewWorkoutImportService(workouts, exerciseTemplates, personalRecords, notificationSvc, dashboardCache, currentSvc, logger)
	notificationPreferenceSvc := services.NewNotificationPreferenceService(notificationRepo, notificationSvc, currentSvc, logger)
	exerciseSvc := services.NewExerciseService(exercises, exerciseTemplates, workouts, routines, contracts, notificationSvc, activitySvc, dashboardCache, currentSvc, logger)
	setSvc := services.NewSetService(sets, exercises, workouts, routines, contracts, notificationSvc, currentSvc, logger)
	dashboardSvc := services.NewDashboardService(dashboardRepo, currentSvc, dCache, logger)
	analyticsSvc := services.NewAnalyticsService(analyticsRepo, contracts, clients, notificationSvc, dashboardCache, currentSvc, logger)
	messageKeyBackupSvc := services.NewMessageKeyBackup(currentSvc, messageKeyBackups, logger)
	portfolioSvc := services.NewPortfolioService(
		profileRepo, socialLinkRepo, tagRepo, tagAssignRepo,
		galleryRepo, testimonialRepo, viewRepo, slugHistoryRepo, statsRepo,
		trainers, currentSvc, notificationSvc, dCache, logger,
	)
	portfolioSvc.WithEmailGuard(emailConfirmationSvc)
	// #356: trainers' invite codes; clients can sign up with one.
	trainerInviteSvc := services.NewTrainerInviteService(
		db.NewTrainerInviteRepository(gormDb, logger), trainers, contracts, profileRepo,
		currentSvc, notificationSvc, dashboardCache, subscriptionService, os.Getenv("FRONTEND_URL"), logger,
	)
	clientSvc.(*services.ClientService).WithInvites(trainerInviteSvc)
	adminTagSvc := services.NewAdminTagService(tagRepo, logger)
	notificationListener := db.NewPgNotificationListener(dbConfig.NotificationDSN, logger)
	sseSvc := services.NewSSEService(notificationListener, currentSvc, messagesSvc, dCache, logger)

	if err := localization.InitTranslations(); err != nil {
		logger.ErrorContext(ctx, "Failed to initialize translations", zap.Error(err))
		panic(fmt.Sprintf("Failed to initialize translations: %v", err))
	}

	app := &App{
		logger:              logger,
		env:                 env,
		accountSvc:          accountSvc,
		trainerSvc:          trainerSvc,
		clientSvc:           clientSvc,
		syncSvc:             syncSvc,
		contractSvc:         contractSvc,
		chatSvc:             chatSvc,
		sseSvc:              sseSvc,
		messagesSvc:         messagesSvc,
		userSvc:             userSvc,
		exerciseTemplateSvc: exerciseTemplateSvc,
		routineSvc:          routineSvc,
		programSvc:          programSvc,
		subscriptionService: subscriptionService,
		workoutSvc:          workoutSvc,
		workoutImportSvc:    workoutImportSvc,
		exerciseSvc:         exerciseSvc,
		setSvc:              setSvc,
		dashboardSvc:        dashboardSvc,
		personalRecordSvc:   personalRecordSvc,
		notificationPrefSvc: notificationPreferenceSvc,
		emailConfirmSvc:     emailConfirmationSvc,
		trainerInviteSvc:    trainerInviteSvc,
		analyticsSvc:        analyticsSvc,
		messageKeyBackupSvc: messageKeyBackupSvc,
		portfolioSvc:        portfolioSvc,
		adminTagSvc:         adminTagSvc,
		affiliateSvc:        affiliateSvc,
		activitySvc:         activitySvc,
		uploadSvc:           uploadSvc,
	}

	e := setupRouter(app, accounts, currentSvc)

	// Contract expiration cron scheduler
	contractExpirationSvc := services.NewContractExpirationService(contracts, notificationSvc, dashboardCache, subscriptionService, logger)
	weeklyMeasurementReminderSvc := services.NewWeeklyMeasurementReminderService(analyticsRepo, notificationSvc, logger)
	subscriptionReminderSvc := services.NewSubscriptionReminderService(subscriptionRepo, notificationSvc, logger)
	sessionReminderSvc := services.NewSessionReminderService(programs, notificationSvc, logger)
	portfolioActivationCampaignSvc := services.NewPortfolioActivationCampaignService(trainers, notificationSvc, logger)
	retentionRepo := db.NewRetentionNotificationRepository(gormDb, logger)
	trainerActivitySvc := services.NewTrainerActivityNotificationService(retentionRepo, notificationRepo, notificationRepo, dashboardRepo, notificationSvc, logger)
	planNotificationSvc := services.NewPlanNotificationService(notificationRepo, programs, routines, trainers, notificationSvc, logger)
	contractEndingReminderSvc := services.NewContractEndingReminderService(retentionRepo, notificationRepo, notificationSvc, logger)
	notificationDeliveryCleanupSvc := services.NewNotificationDeliveryCleanupService(notificationRepo, logger)
	workoutSvc.WithCompletionNotifier(trainerActivitySvc)
	routineSvc.WithPlanNotifier(planNotificationSvc)
	exerciseSvc.WithPlanNotifier(planNotificationSvc)
	setSvc.WithPlanNotifier(planNotificationSvc)
	programSvc.WithPlanNotifier(planNotificationSvc)
	programCompletionSvc := services.NewProgramCompletionService(programs, notificationSvc, dashboardCache, logger)
	cronScheduler := cron.New(cron.WithSeconds())
	_, err = cronScheduler.AddFunc("0 5 0 * * *", func() {
		count, cronErr := contractExpirationSvc.ExpireContracts(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to expire contracts", zap.Error(cronErr))
			return
		}
		if count > 0 {
			logger.InfoContext(ctx, "Cron: expired training contracts", zap.Int("count", count))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule contract expiration cron job", zap.Error(err))
	}

	_, err = cronScheduler.AddFunc("0 0 9 * * 1", func() {
		result, cronErr := weeklyMeasurementReminderSvc.SendReminders(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to send weekly measurement reminders", zap.Error(cronErr))
			return
		}

		if result.ScannedClients > 0 || result.NotifiedClients > 0 {
			logger.InfoContext(ctx, "Cron: weekly measurement reminders processed",
				zap.Int("scanned_clients", result.ScannedClients),
				zap.Int("eligible_clients", result.EligibleClients),
				zap.Int("notified_clients", result.NotifiedClients),
				zap.Time("cutoff", result.Cutoff))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule weekly measurement reminder cron job", zap.Error(err))
	}

	_, err = cronScheduler.AddFunc("0 0 10 * * *", func() {
		result, cronErr := subscriptionReminderSvc.SendReminders(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to send subscription expiry reminders", zap.Error(cronErr))
			return
		}

		if result.Scanned > 0 || result.Notified > 0 || result.Failed > 0 {
			logger.InfoContext(ctx, "Cron: subscription expiry reminders processed",
				zap.Int("scanned", result.Scanned),
				zap.Int("notified", result.Notified),
				zap.Int("failed", result.Failed))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule subscription reminder cron job", zap.Error(err))
	}

	_, err = cronScheduler.AddFunc("0 0 18 * * *", func() {
		result, cronErr := sessionReminderSvc.SendReminders(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to send session reminders", zap.Error(cronErr))
			return
		}

		if result.ScannedSessions > 0 || result.NotifiedSessions > 0 {
			logger.InfoContext(ctx, "Cron: session reminders processed",
				zap.Int("scanned_sessions", result.ScannedSessions),
				zap.Int("notified_sessions", result.NotifiedSessions))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule session reminder cron job", zap.Error(err))
	}

	_, err = cronScheduler.AddFunc("0 0 11 * * *", func() {
		result, cronErr := portfolioActivationCampaignSvc.Run(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to run portfolio activation campaign", zap.Error(cronErr))
			return
		}

		if result.ScannedTrainers > 0 || result.NotifiedTrainers > 0 {
			logger.InfoContext(ctx, "Cron: portfolio activation campaign processed",
				zap.Int("scanned_trainers", result.ScannedTrainers),
				zap.Int("eligible_trainers", result.EligibleTrainers),
				zap.Int("notified_trainers", result.NotifiedTrainers))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule portfolio activation campaign cron job", zap.Error(err))
	}

	// Retention notifications (#357, #358, #359).
	// Debounced "your coach updated your plan" pushes: flush every minute.
	_, err = cronScheduler.AddFunc("0 * * * * *", func() {
		result, cronErr := planNotificationSvc.Flush(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to flush plan notifications", zap.Error(cronErr))
			return
		}
		if result.Due > 0 {
			logger.InfoContext(ctx, "Cron: plan notifications processed",
				zap.Int("due", result.Due),
				zap.Int("notified", result.Notified),
				zap.Int("retrying", result.Retrying))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule plan notification flush cron job", zap.Error(err))
	}

	// Hourly so a block ends close to midnight in every client timezone, not
	// just UTC's.
	_, err = cronScheduler.AddFunc("0 10 * * * *", func() {
		result, cronErr := programCompletionSvc.CompleteFinishedPrograms(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to complete finished programs", zap.Error(cronErr))
		} else if result.Completed > 0 {
			logger.InfoContext(ctx, "Cron: finished programs completed",
				zap.Int("completed", result.Completed))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule program completion cron job", zap.Error(err))
	}

	// Morning trainer alerts: missed sessions + opt-in quiet-clients summary.
	_, err = cronScheduler.AddFunc("0 0 8 * * *", func() {
		missed, cronErr := trainerActivitySvc.SendMissedSessionAlerts(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to send missed-session alerts", zap.Error(cronErr))
		} else if missed.Scanned > 0 || missed.Notified > 0 {
			logger.InfoContext(ctx, "Cron: missed-session alerts processed",
				zap.Int("scanned_sessions", missed.Scanned),
				zap.Int("notified_trainers", missed.Notified))
		}

		quiet, cronErr := trainerActivitySvc.SendInactiveClientsSummaries(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to send inactive-clients summaries", zap.Error(cronErr))
		} else if quiet.Scanned > 0 || quiet.Notified > 0 {
			logger.InfoContext(ctx, "Cron: inactive-clients summaries processed",
				zap.Int("opted_in_trainers", quiet.Scanned),
				zap.Int("notified_trainers", quiet.Notified))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule trainer alert cron job", zap.Error(err))
	}

	_, err = cronScheduler.AddFunc("0 30 9 * * *", func() {
		result, cronErr := contractEndingReminderSvc.SendReminders(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to send contract-ending reminders", zap.Error(cronErr))
			return
		}
		if result.ScannedContracts > 0 || result.Notified > 0 {
			logger.InfoContext(ctx, "Cron: contract-ending reminders processed",
				zap.Int("scanned_contracts", result.ScannedContracts),
				zap.Int("notified", result.Notified))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule contract-ending reminder cron job", zap.Error(err))
	}

	// Keep notification_deliveries small: claims older than 30 days are never checked.
	_, err = cronScheduler.AddFunc("0 15 3 * * *", func() {
		if _, cronErr := notificationDeliveryCleanupSvc.Run(ctx); cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to delete old notification deliveries", zap.Error(cronErr))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule notification delivery cleanup cron job", zap.Error(err))
	}

	// Run initial expiration check for contracts that expired while server was down
	go func() {
		count, initialErr := contractExpirationSvc.ExpireContracts(ctx)
		if initialErr != nil {
			logger.ErrorContext(ctx, "Initial contract expiration check failed", zap.Error(initialErr))
			return
		}
		if count > 0 {
			logger.InfoContext(ctx, "Initial run: expired training contracts", zap.Int("count", count))
		}
	}()

	// #355: confirmation reminders (day 2 / day 7) and removal of abandoned
	// unconfirmed accounts (frees the email for its real owner).
	_, err = cronScheduler.AddFunc("0 45 9 * * *", func() {
		result, cronErr := emailConfirmationSvc.SendReminders(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to send email confirmation reminders", zap.Error(cronErr))
			return
		}
		if result.Processed > 0 || result.Failed > 0 {
			logger.InfoContext(ctx, "Cron: email confirmation reminders processed",
				zap.Int("sent", result.Processed), zap.Int("failed", result.Failed))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule email confirmation reminder cron job", zap.Error(err))
	}

	_, err = cronScheduler.AddFunc("0 30 3 * * *", func() {
		result, cronErr := emailConfirmationSvc.RemoveAbandonedUnconfirmed(ctx)
		if cronErr != nil {
			logger.ErrorContext(ctx, "Cron: failed to remove abandoned unconfirmed accounts", zap.Error(cronErr))
			return
		}
		if result.Processed > 0 || result.Failed > 0 {
			logger.InfoContext(ctx, "Cron: abandoned unconfirmed accounts processed",
				zap.Int("removed", result.Processed), zap.Int("failed", result.Failed))
		}
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to schedule unconfirmed account cleanup cron job", zap.Error(err))
	}

	cronScheduler.Start()

	adminActionRepo := db.NewAdminActionRepository(gormDb, logger)
	adminTrainerSvc := services.NewAdminTrainer(trainers, profileRepo, accounts, adminActionRepo, subscriptionRepo, paymentRepo, deletionRepo, referralRepo, notificationSvc, logger)
	adminWebhookSvc := services.NewAdminWebhook(webhookEventRepo, logger)
	adminPaymentSvc := services.NewAdminPayment(paymentRepo, logger)
	adminDeletionSvc := services.NewAdminDeletion(deletionRepo, logger)
	adminExerciseTemplateSvc := services.NewAdminExerciseTemplate(exerciseTemplates, uploadSvc, logger)
	adminClientSvc := services.NewAdminClient(clients, logger)
	adminActivitySvc := services.NewAdminActivity(activityLogs, logger)
	azureValidator := azuread.NewValidator()
	controllers.NewAdmin(e, adminTrainerSvc, adminWebhookSvc, adminPaymentSvc, adminDeletionSvc, azureValidator, logger)
	controllers.NewAdminExerciseTemplate(e, adminExerciseTemplateSvc)
	controllers.NewAdminClient(e, adminClientSvc)
	controllers.NewAdminActivity(e, adminActivitySvc)
	controllers.NewAdminTag(e, app.adminTagSvc)

	// Admin-only manual triggers for the reminder/cron jobs (QA tooling).
	// Reuses the already-constructed job services; does not affect cron scheduling.
	adminJobsSvc := services.NewAdminJobs(
		subscriptionReminderSvc,
		weeklyMeasurementReminderSvc,
		sessionReminderSvc,
		portfolioActivationCampaignSvc,
		contractExpirationSvc,
		notificationSvc,
		accounts,
		logger,
	)
	adminJobsSvc.WithRetentionJobs(trainerActivitySvc, contractEndingReminderSvc)
	adminJobsSvc.WithProgramCompletion(programCompletionSvc)
	controllers.NewAdminJobs(e, adminJobsSvc)

	// Basic health/root check endpoints
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
	})

	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"application":   "MyFitnessGoals API",
			"version":       "1.0.0",
			"environment":   app.env,
			"documentation": "https://docs.myfitnessgoals.app",
		})
	})

	logger.InfoContext(ctx, "Starting HTTP server on port 8080")

	server := &http.Server{
		Addr:              ":8080",
		Handler:           e,
		ReadHeaderTimeout: serverReadHeaderTimeout,
		ReadTimeout:       serverReadTimeout,
		WriteTimeout:      serverWriteTimeout,
		IdleTimeout:       serverIdleTimeout,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.ErrorContext(ctx, "Failed to start server", zap.Error(err))
			panic("Failed to start server: " + err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.InfoContext(ctx, "Received shutdown signal, gracefully shutting down server")

	cronStopCtx := cronScheduler.Stop()
	<-cronStopCtx.Done()
	logger.InfoContext(ctx, "Cron scheduler stopped")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		logger.ErrorContext(ctx, "Server forced to shutdown", zap.Error(err))
		panic("Server forced to shutdown: " + err.Error())
	}
	if err := notificationListener.Close(shutdownCtx); err != nil {
		logger.WarnContext(ctx, "Failed to stop Postgres notification listener cleanly", zap.Error(err))
	}

	logger.InfoContext(ctx, "Server exited cleanly")
}

// TemplateRenderer wraps Go html/template for Echo's Renderer interface.
type TemplateRenderer struct {
	templates *template.Template
}

func (t *TemplateRenderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

func setupRouter(app *App, accountRepo repositories.AccountRepository, currentUserService interfaces.CurrentUserService) *echo.Echo {
	e := echo.New()

	// Parse HTML templates at startup (fail fast on bad templates)
	execPath, _ := os.Executable()
	templatesDir := filepath.Join(filepath.Dir(execPath), "templates")
	// Fallback for local dev: check relative to working directory
	if _, err := os.Stat(templatesDir); os.IsNotExist(err) {
		templatesDir = "templates"
	}
	if _, err := os.Stat(templatesDir); err == nil {
		t := template.Must(template.ParseGlob(filepath.Join(templatesDir, "*.html")))
		e.Renderer = &TemplateRenderer{templates: t}
	}

	// RequestLogger is outermost so it logs the final enriched context (request_id, user_id)
	// after inner middleware (AddToContext, JWT) have populated c.Request().Context().
	e.Use(middleware.RequestLogger(app.logger))

	e.Use(middleware.GlobalErrorHandler(app.logger))

	// Panic recovery middleware
	e.Use(echoMiddleware.Recover())

	// Secure CORS configuration
	allowedOrigins := []string{}
	if app.env == "local" {
		allowedOrigins = []string{"*"}
	} else {
		envOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
		if envOrigins != "" {
			allowedOrigins = strings.Split(envOrigins, ",")
		}
	}

	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch},
		AllowHeaders: []string{echo.HeaderContentType, echo.HeaderAuthorization},
	}))

	// Add request metadata to context (request_id, user_id, etc.)
	e.Use(middleware.AddToContext)

	// JWT Authentication middleware
	jwtSecret := os.Getenv("JWT_TOKEN_SECRET")
	if jwtSecret == "" {
		panic("JWT_TOKEN_SECRET must not be empty")
	}
	e.Use(echojwt.WithConfig(echojwt.Config{
		SigningKey: []byte(jwtSecret),
		Skipper:    middleware.ShouldSkipAuth,
	}))

	// Automatically sync device language from Accept-Language header
	e.Use(middleware.LanguageSyncMiddleware(accountRepo, currentUserService))

	// Record last activity for authenticated clients/trainers (throttled, fire-and-forget).
	// Registered before RequireSubscription so a request still counts as activity even when
	// the subscription gate blocks it.
	e.Use(middleware.LastActivityMiddleware(accountRepo))

	// Subscription validation middleware
	e.Use(middleware.RequireSubscription(app.logger, app.subscriptionService))

	controllers.NewTrainer(e, app.trainerSvc)
	controllers.NewAccount(e, app.accountSvc)
	controllers.NewClient(e, app.clientSvc)
	controllers.NewSync(e, app.syncSvc)
	controllers.NewTrainingContract(e, app.contractSvc)
	controllers.NewChat(e, app.chatSvc, app.sseSvc, app.logger)
	controllers.NewMessages(e, app.messagesSvc)
	controllers.NewUsers(e, app.userSvc)
	controllers.NewExerciseTemplate(e, app.exerciseTemplateSvc)
	controllers.NewRoutine(e, app.routineSvc, app.workoutSvc)
	controllers.NewProgram(e, app.programSvc)
	controllers.NewWorkout(e, app.workoutSvc, app.workoutImportSvc)
	controllers.NewExercise(e, app.exerciseSvc)
	controllers.NewSet(e, app.setSvc)
	controllers.NewActivity(e, app.activitySvc)
	controllers.NewSubscription(e, app.subscriptionService)
	controllers.NewAffiliate(e, app.affiliateSvc)
	controllers.NewDashboard(e, app.dashboardSvc)
	controllers.NewPersonalRecord(e, app.personalRecordSvc)
	controllers.NewNotificationPreference(e, app.notificationPrefSvc)
	// Resend / change email are throttled per IP (each also has a 1-minute
	// per-account cooldown in the service).
	controllers.NewEmailConfirmation(e, app.emailConfirmSvc, echoMiddleware.RateLimiter(echoMiddleware.NewRateLimiterMemoryStoreWithConfig(
		echoMiddleware.RateLimiterMemoryStoreConfig{Rate: 10, Burst: 10, ExpiresIn: 3 * time.Minute},
	)))
	// Invite lookups are public, so they are throttled per IP against code guessing.
	controllers.NewTrainerInvite(e, app.trainerInviteSvc, echoMiddleware.RateLimiter(echoMiddleware.NewRateLimiterMemoryStoreWithConfig(
		echoMiddleware.RateLimiterMemoryStoreConfig{Rate: 20, Burst: 20, ExpiresIn: 3 * time.Minute},
	)))
	controllers.NewAnalytics(e, app.analyticsSvc)
	controllers.NewMessageKeyBackup(e, app.messageKeyBackupSvc)

	// Portfolio (authenticated trainer routes on main router)
	controllers.NewPortfolio(e, app.portfolioSvc, app.uploadSvc)

	// Public route group (no JWT, no subscription check, no language sync)
	publicGroup := e.Group("")
	controllers.NewPortfolioPublic(publicGroup, app.portfolioSvc)
	controllers.NewPortfolioPage(publicGroup, app.portfolioSvc)

	// Catch-all for undefined routes - must be last
	e.Any("/*", func(c echo.Context) error {
		requestID := ""
		if id := c.Response().Header().Get("X-Request-ID"); id != "" {
			requestID = id
		}
		problemDetails := map[string]interface{}{
			"type":       "https://api.myfitnessgoals.app/errors/NOT_FOUND",
			"title":      "Not Found",
			"status":     404,
			"detail":     "The requested resource was not found.",
			"instance":   c.Request().URL.Path,
			"code":       "EXT_NOT_FOUND",
			"request_id": requestID,
		}
		c.Response().Header().Set(echo.HeaderContentType, "application/problem+json")
		return c.JSON(http.StatusNotFound, problemDetails)
	})

	return e
}

type App struct {
	logger              logging.UnifiedLogger
	env                 string
	accountSvc          interfaces.AccountService
	trainerSvc          interfaces.TrainerService
	clientSvc           interfaces.ClientService
	syncSvc             interfaces.SyncService
	contractSvc         interfaces.TrainingContractService
	chatSvc             interfaces.ChatService
	sseSvc              interfaces.SSEService
	messagesSvc         interfaces.MessagesService
	userSvc             interfaces.UserService
	exerciseTemplateSvc interfaces.ExerciseTemplateService
	routineSvc          interfaces.RoutineService
	programSvc          interfaces.ProgramService
	subscriptionService interfaces.SubscriptionService
	workoutSvc          interfaces.WorkoutService
	workoutImportSvc    interfaces.WorkoutImportService
	exerciseSvc         interfaces.ExerciseService
	setSvc              interfaces.SetService
	dashboardSvc        interfaces.DashboardService
	personalRecordSvc   interfaces.PersonalRecordService
	notificationPrefSvc interfaces.NotificationPreferenceService
	emailConfirmSvc     interfaces.EmailConfirmationService
	trainerInviteSvc    interfaces.TrainerInviteService
	analyticsSvc        interfaces.AnalyticsService
	messageKeyBackupSvc interfaces.MessageKeyBackupService
	portfolioSvc        interfaces.PortfolioService
	adminTagSvc         interfaces.AdminTagService
	affiliateSvc        interfaces.AffiliateService
	activitySvc         interfaces.ActivityService
	uploadSvc           objectstorage.UploadService
}

func CreateUploadService(ctx context.Context) (objectstorage.UploadService, error) {
	accessKey := os.Getenv("DO_SPACES_ACCESS_KEY")
	secretKey := os.Getenv("DO_SPACES_SECRET_KEY")
	bucket := os.Getenv("DO_SPACES_BUCKET")
	endpoint := os.Getenv("DO_SPACES_ENDPOINT")
	region := os.Getenv("DO_SPACES_REGION")

	return objectstorage.NewUploadService(ctx, &objectstorage.Config{
		AccessKey: accessKey,
		SecretKey: secretKey,
		Region:    region,
		Endpoint:  endpoint,
		Bucket:    bucket,
	})
}
