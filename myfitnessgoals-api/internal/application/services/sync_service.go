package services

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
)

type SyncService struct {
	trainersRepo         repositories.TrainerRepository
	accountRepo          repositories.AccountRepository
	clientsRepo          repositories.ClientRepository
	trainingContractRepo repositories.TrainingContractRepository
	messagesRepo         repositories.MessageRepository
	currentUserService   interfaces.CurrentUserService
	chatRepo             repositories.ChatRepository
	exerciseTemplateRepo repositories.ExerciseTemplateRepository
	routineRepo          repositories.RoutineRepository
	programRepo          repositories.ProgramRepository
	workoutRepo          repositories.WorkoutRepository
	exerciseRepo         repositories.ExerciseRepository
	setRepo              repositories.SetRepository
	profileRepo          repositories.TrainerProfileRepository
	tagAssignRepo        repositories.TrainerTagAssignmentRepository
	personalRecordRepo   repositories.PersonalRecordRepository
	logger               logging.UnifiedLogger
}

func NewSync(
	trainersRepo repositories.TrainerRepository,
	accountRepo repositories.AccountRepository,
	clientsRepo repositories.ClientRepository,
	trainingContractRepo repositories.TrainingContractRepository,
	chatRepo repositories.ChatRepository,
	messagesRepo repositories.MessageRepository,
	currentUserService interfaces.CurrentUserService,
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	routineRepo repositories.RoutineRepository,
	programRepo repositories.ProgramRepository,
	workoutRepo repositories.WorkoutRepository,
	exerciseRepo repositories.ExerciseRepository,
	setRepo repositories.SetRepository,
	profileRepo repositories.TrainerProfileRepository,
	tagAssignRepo repositories.TrainerTagAssignmentRepository,
	personalRecordRepo repositories.PersonalRecordRepository,
	logger logging.UnifiedLogger,
) interfaces.SyncService {
	return &SyncService{
		trainersRepo:         trainersRepo,
		accountRepo:          accountRepo,
		clientsRepo:          clientsRepo,
		trainingContractRepo: trainingContractRepo,
		currentUserService:   currentUserService,
		chatRepo:             chatRepo,
		messagesRepo:         messagesRepo,
		exerciseTemplateRepo: exerciseTemplateRepo,
		routineRepo:          routineRepo,
		programRepo:          programRepo,
		workoutRepo:          workoutRepo,
		exerciseRepo:         exerciseRepo,
		setRepo:              setRepo,
		profileRepo:          profileRepo,
		tagAssignRepo:        tagAssignRepo,
		personalRecordRepo:   personalRecordRepo,
		logger:               logger,
	}
}

func (s *SyncService) SyncTrainers(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.TrainerDto, error) {

	s.logger.InfoContext(ctx, "Syncing trainers",
		zap.Int("chunk", command.Chunk),
		zap.Boolp("is_deleted", command.IsDeleted))

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		s.logger.WarnContext(ctx, "Invalid chunk size", zap.Error(err))
		return nil, err
	}

	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	trainers, err := s.trainersRepo.Sync(ctx, command.UpdatedAt, command.Chunk, command.IsDeleted)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to sync trainers", zap.Error(err))
		return nil, err
	}

	badgesByTrainer := s.loadTrainerBadges(ctx, trainers)
	trainerDTOs := toTrainerSyncDTOs(trainers, currentUser.CanViewInternalTrainers, badgesByTrainer)

	s.logger.InfoContext(ctx, "Trainers synced successfully",
		zap.Int("count", len(trainerDTOs)))

	return trainerDTOs, nil
}

// loadTrainerBadges batch-loads trainer portfolios so the sync payload can carry
// verified/featured badges in one round trip. Best-effort: a nil profileRepo or a
// repository error yields a nil map and trainers sync without badges rather than
// failing the whole request.
//
// Intentionally uses GetByTrainerIds (any non-deleted profile, not just published):
// sync reflects the trainer's admin-set credential/curation flags immediately, even
// before the trainer publishes their portfolio. This differs from the public browse
// list (trainer_service.attachPortfolioPreviews), which uses GetPublishedByTrainerIds
// because that surface is the published-only marketplace view.
func (s *SyncService) loadTrainerBadges(ctx context.Context, trainers []entities.Trainer) map[uuid.UUID]*entities.TrainerProfile {
	if s.profileRepo == nil || len(trainers) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, 0, len(trainers))
	for i := range trainers {
		ids = append(ids, trainers[i].Id)
	}

	profiles, err := s.profileRepo.GetByTrainerIds(ctx, ids)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to load trainer profiles for sync badges, syncing without verified/featured flags",
			zap.Error(err))
		return nil
	}
	return profiles
}

func toTrainerSyncDTOs(trainers []entities.Trainer, canViewInternal bool, badgesByTrainer map[uuid.UUID]*entities.TrainerProfile) []dtos.TrainerDto {
	trainerDTOs := make([]dtos.TrainerDto, 0, len(trainers))
	for i := range trainers {
		if trainers[i].IsInternal && !canViewInternal {
			trainerDTOs = append(trainerDTOs, dtos.TrainerDto{
				Id:         trainers[i].Id,
				IsInternal: true,
				UpdatedAt:  trainers[i].UpdatedAt,
				CreatedAt:  trainers[i].CreatedAt,
				IsDeleted:  true,
				Assets:     []dtos.AccountAssetDto{},
			})
			continue
		}
		dto := *dtos.ToTrainerDto(&trainers[i])
		if profile, ok := badgesByTrainer[trainers[i].Id]; ok && profile != nil {
			dto.IsVerified = profile.IsVerified
			dto.IsFeatured = profile.IsFeatured
		}
		trainerDTOs = append(trainerDTOs, dto)
	}
	return trainerDTOs
}

func (s *SyncService) SyncClients(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.ClientDto, error) {

	s.logger.InfoContext(ctx, "Syncing clients",
		zap.Int("chunk", command.Chunk),
		zap.Boolp("is_deleted", command.IsDeleted))

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		s.logger.WarnContext(ctx, "Invalid chunk size", zap.Error(err))
		return nil, err
	}

	trainer, err := s.currentUserService.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	clients, err := s.clientsRepo.Sync(ctx, command.UpdatedAt, command.Chunk, command.IsDeleted, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to sync clients", zap.Error(err))
		return nil, err
	}

	clientDTOs := dtos.ToClientDTOs(clients)

	s.logger.InfoContext(ctx, "Clients synced successfully",
		zap.Int("count", len(clientDTOs)))

	return clientDTOs, nil
}

func (s *SyncService) SyncTrainingContracts(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.TrainingContractDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	var contracts []entities.TrainingContract

	if currentUser.Type == entities.TrainerAccount {
		contracts, err = s.trainingContractRepo.SyncTrainerTrainingContracts(
			ctx,
			command.UpdatedAt,
			command.Chunk,
			command.IsDeleted,
			currentUser.Id)
	} else {
		contracts, err = s.trainingContractRepo.SyncClientTrainingContracts(
			ctx,
			command.UpdatedAt,
			command.Chunk,
			command.IsDeleted,
			currentUser.Id)
	}

	if err != nil {
		return nil, err
	}

	contractDTOs := dtos.ToTrainingContractDTOs(contracts)

	return contractDTOs, nil
}

func (s *SyncService) SyncChats(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.ChatDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	chats, err := s.chatRepo.Sync(
		ctx,
		command.UpdatedAt,
		command.Chunk,
		command.IsDeleted,
		currentUser.Id,
	)

	if err != nil {
		return nil, err
	}

	chatDtos := dtos.ToChatDTOs(chats)
	return chatDtos, nil
}

func (s *SyncService) SyncMessages(
	ctx context.Context,
	command *commands.SyncMessagesCommand) ([]dtos.MessageDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	messages, err := s.messagesRepo.Sync(
		ctx,
		command.ChatId,
		command.UpdatedAt,
		command.Chunk,
		command.IsDeleted,
	)

	if err != nil {
		return nil, err
	}

	messageDtos := dtos.ToMessageDTOs(messages)
	return messageDtos, nil
}

func (s *SyncService) InitSyncChats(ctx context.Context) ([]dtos.ChatDto, error) {
	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	isDeleted := false
	chats, err := s.chatRepo.GetAll(ctx, currentUser.Id, &isDeleted)
	if err != nil {
		return nil, apperrors.NewNotFoundError(
			apperrors.ErrChatNotFound,
			"no_chats_found",
		)
	}

	g, ctx := errgroup.WithContext(ctx)
	sem := semaphore.NewWeighted(10) // max 10 concurrent fetches

	for i := range chats {
		i := i
		if err := sem.Acquire(ctx, 1); err != nil {
			return nil, err
		}

		g.Go(func() error {
			defer sem.Release(1)

			messages, err := s.messagesRepo.GetOlderMessages(ctx, chats[i].Id, time.Now().UTC())
			if err != nil {
				return err
			}
			chats[i].AddMessages(messages)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	chatDTOs := dtos.ToChatDTOs(chats)
	return chatDTOs, nil
}
func (s *SyncService) SyncExerciseTemplates(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.ExerciseTemplateDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	templates, err := s.exerciseTemplateRepo.Sync(
		ctx,
		command.UpdatedAt,
		command.Chunk,
		command.IsDeleted,
		user.Id,
	)
	if err != nil {
		return nil, err
	}

	lang := contextutils.GetLanguage(ctx)
	return dtos.ToExerciseTemplateDTOs(templates, lang), nil
}

func (s *SyncService) SyncRoutines(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.RoutineDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	routines, err := s.routineRepo.Sync(
		ctx,
		command.UpdatedAt,
		command.Chunk,
		command.IsDeleted,
		user.Id,
		user.Type,
	)
	if err != nil {
		return nil, err
	}

	return dtos.ToRoutineDTOs(routines, contextutils.GetLanguage(ctx)), nil
}

func (s *SyncService) SyncProgramAssignments(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.ProgramAssignmentDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	assignments, err := s.programRepo.SyncAssignments(
		ctx, command.UpdatedAt, command.LastId, command.Chunk, command.IsDeleted, user.Id, user.Type,
	)
	if err != nil {
		return nil, err
	}

	assignmentIds := make([]uuid.UUID, len(assignments))
	for i := range assignments {
		assignmentIds[i] = assignments[i].Id
	}
	trainingMaxesByAssignment, err := s.programRepo.GetTrainingMaxesForAssignments(ctx, assignmentIds)
	if err != nil {
		return nil, err
	}

	return dtos.ToProgramAssignmentDTOs(assignments, trainingMaxesByAssignment), nil
}

func (s *SyncService) SyncScheduledSessions(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.ScheduledSessionDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	sessions, err := s.programRepo.SyncScheduledSessions(
		ctx, command.UpdatedAt, command.LastId, command.Chunk, command.IsDeleted, user.Id, user.Type,
	)
	if err != nil {
		return nil, err
	}

	return dtos.ToScheduledSessionDTOs(sessions), nil
}

func (s *SyncService) SyncPersonalRecords(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.PersonalRecordDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	records, err := s.personalRecordRepo.Sync(
		ctx, command.UpdatedAt, command.LastId, command.Chunk, command.IsDeleted, user.Id,
	)
	if err != nil {
		return nil, err
	}

	return dtos.ToPersonalRecordDtos(records), nil
}

func (s *SyncService) SyncWorkouts(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.WorkoutDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	workouts, err := s.workoutRepo.Sync(
		ctx,
		command.UpdatedAt,
		command.Chunk,
		command.IsDeleted,
		user.Id,
		user.Type,
	)
	if err != nil {
		return nil, err
	}

	return dtos.ToWorkoutDtos(workouts, contextutils.GetLanguage(ctx)), nil
}

func (s *SyncService) SyncExercises(
	ctx context.Context,
	command *commands.SyncCommand) ([]dtos.ExerciseDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	exercises, err := s.exerciseRepo.Sync(
		ctx,
		command.UpdatedAt,
		command.Chunk,
		command.IsDeleted,
		user.Id,
		user.Type,
	)
	if err != nil {
		return nil, err
	}

	return dtos.ToExerciseDtos(exercises, contextutils.GetLanguage(ctx)), nil
}

func (s *SyncService) SyncSets(
	ctx context.Context,
	command *commands.SyncCommand,
) ([]dtos.SetDto, error) {

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		return nil, err
	}

	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	sets, err := s.setRepo.Sync(
		ctx,
		command.UpdatedAt,
		command.Chunk,
		command.IsDeleted,
		user.Id,
		user.Type,
	)
	if err != nil {
		return nil, err
	}

	return dtos.ToSetDtos(sets), nil
}

func (s *SyncService) SyncPortfolios(
	ctx context.Context,
	command *commands.SyncCommand,
) ([]dtos.TrainerProfileDto, error) {

	s.logger.InfoContext(ctx, "Syncing portfolios",
		zap.Int("chunk", command.Chunk),
		zap.Boolp("is_deleted", command.IsDeleted))

	if err := utils.ValidateChunkSize(command.Chunk); err != nil {
		s.logger.WarnContext(ctx, "Invalid chunk size", zap.Error(err))
		return nil, err
	}

	profiles, err := s.profileRepo.Sync(ctx, command.UpdatedAt, command.Chunk, command.IsDeleted)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to sync portfolios", zap.Error(err))
		return nil, err
	}

	lang := contextutils.GetLanguage(ctx)

	trainerIds := make([]uuid.UUID, 0, len(profiles))
	for i := range profiles {
		trainerIds = append(trainerIds, profiles[i].TrainerId)
	}

	tagsByTrainer, err := s.tagAssignRepo.GetTagsByTrainerIds(ctx, trainerIds)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to batch-fetch tags for portfolio sync, continuing without tags", zap.Error(err))
		tagsByTrainer = map[uuid.UUID][]entities.TrainerTag{}
	}

	tagDtosByTrainer := make(map[uuid.UUID][]dtos.TrainerTagDto, len(tagsByTrainer))
	for trainerId, tags := range tagsByTrainer {
		tagDtosByTrainer[trainerId] = dtos.ToTrainerTagDtos(tags, lang)
	}

	coverImageByTrainer := s.coverImagesByTrainer(ctx, trainerIds)

	profileDTOs := dtos.ToTrainerProfileDTOs(profiles, tagDtosByTrainer, coverImageByTrainer)

	s.logger.InfoContext(ctx, "Portfolios synced successfully",
		zap.Int("count", len(profileDTOs)))

	return profileDTOs, nil
}

// coverImagesByTrainer batch-loads trainers and returns a map of trainer ID to
// their cover image URL. Trainers without a cover image are omitted. A failure
// is logged and yields an empty map so portfolio sync still succeeds.
func (s *SyncService) coverImagesByTrainer(ctx context.Context, trainerIds []uuid.UUID) map[uuid.UUID]string {
	if len(trainerIds) == 0 {
		return map[uuid.UUID]string{}
	}

	trainers, err := s.trainersRepo.GetByIds(ctx, trainerIds)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to batch-fetch trainers for portfolio sync cover images, continuing without them", zap.Error(err))
		return map[uuid.UUID]string{}
	}

	coverImageByTrainer := make(map[uuid.UUID]string, len(trainers))
	for i := range trainers {
		if trainers[i].Account == nil {
			continue
		}
		for _, asset := range trainers[i].Account.Assets {
			if asset.Type == valueobjects.AccountAssetTypeCoverImage {
				coverImageByTrainer[trainers[i].Id] = asset.Url
				break
			}
		}
	}
	return coverImageByTrainer
}
