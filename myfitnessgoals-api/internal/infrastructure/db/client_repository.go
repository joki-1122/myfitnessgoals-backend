package db

import (
	"context"
	"errors"
	"strings"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

type GormClientRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormClientRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormClientRepository {
	return &GormClientRepository{db: db, logger: logger}
}

func (repo *GormClientRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	trainerId uuid.UUID) ([]entities.Client, error) {

	var dbClients []Client

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "clients").
		IsDeleted(isDeleted, "clients")

	// A trainer can see a client when EITHER:
	//   - they have a training contract together, OR
	//   - the client started a chat with them (even with no contract).
	// Without the chat branch, contractless clients show up in the trainer's
	// chat list with no name, because the Client record never syncs.
	contractClientIds := repo.db.WithContext(ctx).
		Table("training_contracts").
		Select("client_id").
		Where("trainer_id = ?", trainerId)
	chatClientIds := repo.db.WithContext(ctx).
		Table("chats").
		Select("client_id").
		Where("trainer_id = ?", trainerId).
		Where("deleted_at IS NULL")

	builder.db = builder.db.
		Joins("JOIN accounts ON accounts.id = clients.id").
		Where("accounts.deleted_at IS NULL").
		Where("clients.id IN (?) OR clients.id IN (?)", contractClientIds, chatClientIds).
		Preload("Account").
		Preload("Account.AccountAssets")

	if err := builder.db.
		Order("clients.updated_at ASC").
		Limit(chunk).
		Find(&dbClients).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync clients",
			zap.String("trainer_id", trainerId.String()),
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	clients := toClients(dbClients)
	return clients, nil
}

func (repo *GormClientRepository) Create(ctx context.Context, client *entities.Client) error {
	dbClient := toDbClient(client)

	if err := repo.db.WithContext(ctx).Create(dbClient).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create client",
			zap.String("client_id", client.Id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormClientRepository) GetClientById(ctx context.Context, id uuid.UUID) (*entities.Client, error) {
	dbClient := &Client{}

	err := repo.db.WithContext(ctx).
		Where("clients.id = ?", id).
		Preload("Account").
		Preload("Account.AccountAssets").
		First(dbClient).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrClientNotFound,
				"client_not_found",
			).WithResourceID(id)
		}
		repo.logger.ErrorContext(ctx, "Failed to get client by ID",
			zap.String("client_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	client := toClient(dbClient)

	return client, nil
}

// GetByIds batch-loads clients by primary key with their account assets
// preloaded. Soft-deleted clients are included so chat lists can still render a
// (possibly anonymized) name for a departed participant. The result order is
// not guaranteed; callers index by Id.
func (repo *GormClientRepository) GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.Client, error) {
	if len(ids) == 0 {
		return []entities.Client{}, nil
	}

	var dbClients []Client
	if err := repo.db.WithContext(ctx).
		Where("clients.id IN ?", ids).
		Preload("Account").
		Preload("Account.AccountAssets").
		Find(&dbClients).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get clients by IDs",
			zap.Int("count", len(ids)),
			zap.Error(err))
		return nil, err
	}

	return toClients(dbClients), nil
}

func (repo *GormClientRepository) GetClientByEmail(ctx context.Context, email string) (*entities.Client, error) {
	dbClient := &Client{}

	err := repo.db.WithContext(ctx).
		Joins("JOIN accounts ON accounts.id = clients.id").
		Where("LOWER(accounts.email) = LOWER(?)", email).
		Where("accounts.type = ?", entities.ClientAccount).
		Where("accounts.deleted_at IS NULL").
		Where("clients.deleted_at IS NULL").
		Preload("Account").
		Preload("Account.AccountAssets").
		First(dbClient).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrClientNotFound,
				"client_not_found",
			)
		}
		repo.logger.ErrorContext(ctx, "Failed to get client by email",
			zap.String("email", email),
			zap.Error(err))
		return nil, err
	}

	client := toClient(dbClient)
	return client, nil
}

func (repo *GormClientRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := repo.db.WithContext(ctx).Delete(&Client{Id: id}).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete client",
			zap.String("client_id", id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormClientRepository) Update(ctx context.Context, client *entities.Client) error {
	dbClient := toDbClient(client)

	if err := repo.db.WithContext(ctx).Model(&Client{}).Where("id = ?", dbClient.Id).
		Select("first_name", "last_name", "sex", "date_of_birth", "weight_in_grams", "height_in_millimeters", "updated_at").
		Updates(dbClient).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update client",
			zap.String("client_id", client.Id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormClientRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&Client{}).Where("id = ?", id).Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check if client exists",
			zap.String("client_id", id.String()),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

// adminClientListRow mirrors the columns selected by GetPaginatedAdmin. It is
// purely a GORM scan target — never escapes the repo.
type adminClientListRow struct {
	ID                   uuid.UUID  `gorm:"column:id"`
	FirstName            string     `gorm:"column:first_name"`
	LastName             string     `gorm:"column:last_name"`
	Email                string     `gorm:"column:email"`
	Sex                  string     `gorm:"column:sex"`
	DateOfBirth          time.Time  `gorm:"column:date_of_birth"`
	CreatedAt            time.Time  `gorm:"column:created_at"`
	AssignedTrainerID    *uuid.UUID `gorm:"column:assigned_trainer_id"`
	AssignedTrainerName  *string    `gorm:"column:assigned_trainer_name"`
	ActiveContractsTotal int        `gorm:"column:active_contracts_total"`
	LastActiveAt         time.Time  `gorm:"column:last_active_at"`
	ProfileImageURL      *string    `gorm:"column:profile_image_url"`
}

// GetPaginatedAdmin returns one page of clients with their currently assigned
// trainer (if any). A client is "assigned" when at least one training_contract
// row has contract_status='active' and deleted_at IS NULL. When multiple active
// contracts exist, we surface the most recent one and report the total via
// active_contracts_total so the UI can render "+N more".
//
// trainerId != nil filters to clients with an active contract for that trainer.
// unassignedOnly=true filters to clients with zero active contracts. These two
// filters are mutually exclusive — if both are set, trainerId wins.
func (repo *GormClientRepository) GetPaginatedAdmin(
	ctx context.Context,
	page, pageSize int,
	search string,
	trainerId *uuid.UUID,
	unassignedOnly bool,
	sort string,
) ([]repositories.AdminClientRow, int64, error) {

	const activeContractStatus = "active"

	// "last_active" surfaces the most dormant accounts first (ascending), which is the
	// retention use case; "last_active_desc" flips it to most recently active first.
	// Everything else keeps the default newest-first ordering. clients.id breaks
	// timestamp ties so pagination stays stable across pages.
	orderBy := "clients.created_at DESC, clients.id"
	switch sort {
	case "last_active":
		orderBy = "accounts.last_active_at ASC, clients.id"
	case "last_active_desc":
		orderBy = "accounts.last_active_at DESC, clients.id"
	}

	// Subquery: most recent active contract per client (trainer_id + created_at).
	// LATERAL gives us LIMIT 1 per client without a window function.
	mostRecent := `
		LEFT JOIN LATERAL (
			SELECT tc.trainer_id, tc.created_at
			FROM training_contracts tc
			WHERE tc.client_id = clients.id
			  AND tc.contract_status = ?
			  AND tc.deleted_at IS NULL
			ORDER BY tc.created_at DESC
			LIMIT 1
		) recent ON true
	`

	// Subquery: total active contracts per client (for the "+N more" badge).
	totalActive := `
		LEFT JOIN LATERAL (
			SELECT COUNT(*) AS total
			FROM training_contracts tc2
			WHERE tc2.client_id = clients.id
			  AND tc2.contract_status = ?
			  AND tc2.deleted_at IS NULL
		) active_count ON true
	`

	// Subquery: the client's profile image. Profile images are singletons
	// (re-uploading replaces the previous one), but we ORDER BY created_at DESC
	// LIMIT 1 defensively so a stray duplicate can never make the row ambiguous.
	profileImage := `
		LEFT JOIN LATERAL (
			SELECT aa.url
			FROM account_assets aa
			WHERE aa.account_id = clients.id
			  AND aa.type = ?
			ORDER BY aa.created_at DESC
			LIMIT 1
		) profile ON true
	`

	base := repo.db.WithContext(ctx).
		Table("clients").
		Joins("JOIN accounts ON accounts.id = clients.id").
		Joins(mostRecent, activeContractStatus).
		Joins(totalActive, activeContractStatus).
		Joins(profileImage, string(valueobjects.AccountAssetTypeProfileImage)).
		Joins("LEFT JOIN trainers ON trainers.id = recent.trainer_id").
		Where("clients.deleted_at IS NULL").
		Where("accounts.deleted_at IS NULL")

	if s := strings.TrimSpace(search); s != "" {
		pattern := "%" + s + "%"
		base = base.Where(
			"clients.first_name ILIKE ? OR clients.last_name ILIKE ? OR accounts.email ILIKE ?",
			pattern, pattern, pattern,
		)
	}

	switch {
	case trainerId != nil:
		base = base.Where("recent.trainer_id = ?", *trainerId)
	case unassignedOnly:
		base = base.Where("recent.trainer_id IS NULL")
	}

	// Total count first (without LIMIT/OFFSET).
	var total int64
	if err := base.Session(&gorm.Session{}).
		Select("COUNT(*)").Count(&total).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count admin client rows", zap.Error(err))
		return nil, 0, err
	}

	if total == 0 {
		return []repositories.AdminClientRow{}, 0, nil
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	var rows []adminClientListRow
	err := base.
		Select(`
			clients.id,
			clients.first_name,
			clients.last_name,
			accounts.email,
			clients.sex,
			clients.date_of_birth,
			clients.created_at,
			recent.trainer_id AS assigned_trainer_id,
			CASE WHEN trainers.id IS NOT NULL
				THEN trainers.first_name || ' ' || trainers.last_name
				ELSE NULL
			END AS assigned_trainer_name,
			COALESCE(active_count.total, 0) AS active_contracts_total,
			accounts.last_active_at AS last_active_at,
			profile.url AS profile_image_url
		`).
		Order(orderBy).
		Limit(pageSize).
		Offset(offset).
		Scan(&rows).Error
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to fetch admin client rows",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	// Iterate by index to avoid copying each ~152-byte row.
	out := make([]repositories.AdminClientRow, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		out = append(out, repositories.AdminClientRow{
			Id:                   r.ID,
			FirstName:            r.FirstName,
			LastName:             r.LastName,
			Email:                r.Email,
			Sex:                  r.Sex,
			DateOfBirth:          r.DateOfBirth,
			CreatedAt:            r.CreatedAt,
			AssignedTrainerId:    r.AssignedTrainerID,
			AssignedTrainerName:  r.AssignedTrainerName,
			ActiveContractsTotal: r.ActiveContractsTotal,
			LastActiveAt:         r.LastActiveAt,
			ProfilePictureUrl:    r.ProfileImageURL,
		})
	}

	return out, total, nil
}

// GetClientStats returns the admin acquisition rollup: total clients all-time,
// counts for the last 7 and 30 days, plus a gap-filled daily series of length
// `days`. Days outside the requested window are clamped to [1, 365].
func (repo *GormClientRepository) GetClientStats(
	ctx context.Context,
	days int,
) (repositories.AdminClientStats, error) {

	if days < 1 {
		days = 30
	}
	if days > 365 {
		days = 365
	}

	stats := repositories.AdminClientStats{}

	// Total all-time (excludes soft-deleted).
	if err := repo.db.WithContext(ctx).
		Table("clients").
		Where("deleted_at IS NULL").
		Count(&stats.TotalClients).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count total clients", zap.Error(err))
		return stats, err
	}

	// Last 7 / last 30 days (sliding window from now).
	var last7, last30 int64
	if err := repo.db.WithContext(ctx).
		Table("clients").
		Where("deleted_at IS NULL").
		Where("created_at >= NOW() - INTERVAL '7 days'").
		Count(&last7).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count clients in last 7 days", zap.Error(err))
		return stats, err
	}
	stats.NewLast7Days = int(last7)

	if err := repo.db.WithContext(ctx).
		Table("clients").
		Where("deleted_at IS NULL").
		Where("created_at >= NOW() - INTERVAL '30 days'").
		Count(&last30).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count clients in last 30 days", zap.Error(err))
		return stats, err
	}
	stats.NewLast30Days = int(last30)

	// Daily series. We generate a gap-filled date series in Postgres so the
	// client doesn't have to fill holes.
	type dailyRow struct {
		Day   time.Time `gorm:"column:day"`
		Count int       `gorm:"column:count"`
	}
	var rows []dailyRow

	dailySQL := `
		SELECT d::date AS day, COALESCE(s.count, 0) AS count
		FROM generate_series(
			(CURRENT_DATE - ($1::int - 1) * INTERVAL '1 day')::date,
			CURRENT_DATE,
			'1 day'
		) d
		LEFT JOIN (
			SELECT DATE_TRUNC('day', created_at)::date AS day, COUNT(*) AS count
			FROM clients
			WHERE deleted_at IS NULL
			  AND created_at >= CURRENT_DATE - ($1::int - 1) * INTERVAL '1 day'
			GROUP BY 1
		) s ON s.day = d::date
		ORDER BY day ASC
	`

	if err := repo.db.WithContext(ctx).Raw(dailySQL, days).Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to compute daily client signups",
			zap.Int("days", days), zap.Error(err))
		return stats, err
	}

	stats.DailySignups = make([]repositories.AdminDailySignup, 0, len(rows))
	for _, r := range rows {
		stats.DailySignups = append(stats.DailySignups, repositories.AdminDailySignup{
			Day:   r.Day,
			Count: r.Count,
		})
	}

	return stats, nil
}
