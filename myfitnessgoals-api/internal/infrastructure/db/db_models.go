package db

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type Account struct {
	Id                      uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	Email                   string    `gorm:"size:100;uniqueIndex;not null"`
	IsEmailConfirmed        bool
	PasswordHash            string `gorm:"not null"`
	CreatedAt               time.Time
	UpdatedAt               time.Time
	LastActiveAt            time.Time  `gorm:"not null;default:now()"`
	Type                    string     `gorm:"type:varchar(20)"`
	DeletedAt               *time.Time `gorm:"index"`
	FcmToken                *string    `gorm:"type:varchar(255)"`
	FcmTokenTime            *time.Time
	DeviceLanguage          string  `gorm:"type:varchar(2);default:'en';not null"`
	UnitSystem              string  `gorm:"type:varchar(10);default:'metric';not null"`
	StripeCustomerId        *string `gorm:"size:50;index"`
	HasFreeAccess           bool    `gorm:"default:false;not null"`
	CanViewInternalTrainers bool    `gorm:"default:false;not null"`
	Country                 string  `gorm:"type:varchar(2);not null;default:'HR';index"`

	TermsAcceptedAt   *time.Time
	PrivacyAcceptedAt *time.Time
	TermsVersion      *string `gorm:"type:varchar(32)"`
	PrivacyVersion    *string `gorm:"type:varchar(32)"`

	HealthDataConsentAt      *time.Time
	HealthDataConsentVersion *string `gorm:"type:varchar(32)"`

	ConfirmationEmailSentAt   *time.Time
	ConfirmationRemindersSent int `gorm:"not null;default:0"`

	AccountAssets []AccountAsset
}

type Trainer struct {
	Id          uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	FirstName   string    `gorm:"size:50;not null"`
	LastName    string    `gorm:"size:50;not null"`
	Sex         string    `gorm:"type:varchar(5);not null"`
	DateOfBirth time.Time
	IsInternal  bool `gorm:"default:false;not null;index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time  `gorm:"index:idx_updated_deleted"`
	DeletedAt   *time.Time `gorm:"index:idx_updated_deleted"`

	PortfolioActivationNotifiedAt *time.Time

	Account *Account `gorm:"foreignKey:Id;references:Id"`
}

type TrainerAffiliateDBModel struct {
	ID                   uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	TrainerID            uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	AccountID            uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	ReferralCode         string    `gorm:"size:32;not null;uniqueIndex"`
	IsActive             bool      `gorm:"not null;default:true"`
	Status               string    `gorm:"type:varchar(20);not null;default:'active';index"`
	CommissionPercentage float64   `gorm:"type:numeric(5,2);not null;default:0"`
	ContractTerms        string    `gorm:"type:text"`
	InvitedByAdminEmail  string    `gorm:"size:100"`
	InvitedAt            *time.Time
	ContractAcceptedAt   *time.Time
	RejectedAt           *time.Time
	EnrolledAt           time.Time `gorm:"not null"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (TrainerAffiliateDBModel) TableName() string { return "trainer_affiliates" }

type TrainerReferralDBModel struct {
	ID                   uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	AffiliateTrainerID   uuid.UUID `gorm:"type:uuid;not null;index"`
	ReferredTrainerID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	CodeSnapshot         string    `gorm:"size:32;not null"`
	Status               string    `gorm:"type:varchar(20);not null;index"`
	TrialStartedAt       time.Time `gorm:"not null"`
	TrialEndsAt          time.Time `gorm:"not null;index"`
	ConvertedAt          *time.Time
	ExpiredAt            *time.Time
	StripeSubscriptionID *string `gorm:"size:100"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (TrainerReferralDBModel) TableName() string { return "trainer_referrals" }

type Client struct {
	Id                        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	FirstName                 string    `gorm:"size:50;not null"`
	LastName                  string    `gorm:"size:50;not null"`
	Sex                       string    `gorm:"type:varchar(5);not null"`
	WeightInGrams             *int
	HeightInMillimeters       *int
	DateOfBirth               time.Time
	LastMeasurementReminderAt *time.Time
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
	DeletedAt                 *time.Time

	Account *Account `gorm:"foreignKey:Id;references:Id"`
}

type TrainingContract struct {
	Id             uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ClientId       uuid.UUID `gorm:"type:uuid;not null;index:idx_client_updated_deleted"`
	TrainerId      uuid.UUID `gorm:"type:uuid;not null;index:idx_trainer_updated_deleted"`
	StartDate      time.Time `gorm:"not null"`
	EndDate        *time.Time
	ContractStatus string     `gorm:"type:varchar(20)"`
	InitiatedBy    string     `gorm:"type:varchar(20)"`
	RenewedFromId  *uuid.UUID `gorm:"type:uuid"`

	Client  Client  `gorm:"foreignKey:ClientId"`
	Trainer Trainer `gorm:"foreignKey:TrainerId"`

	CreatedAt time.Time
	UpdatedAt time.Time  `gorm:"index:idx_client_updated_deleted;index:idx_trainer_updated_deleted"`
	DeletedAt *time.Time `gorm:"index:idx_client_updated_deleted;index:idx_trainer_updated_deleted"`
}

type Chat struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ClientId  uuid.UUID `gorm:"type:uuid;index:idx_client_trainer,unique"`
	TrainerId uuid.UUID `gorm:"type:uuid;index:idx_client_trainer,unique"`

	Client  Client  `gorm:"foreignKey:ClientId"`
	Trainer Trainer `gorm:"foreignKey:TrainerId"`

	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
	IsDisabled bool
}

type Message struct {
	Id         uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ChatId     uuid.UUID `gorm:"type:uuid;not null;index:idx_chat_id"`
	SenderId   uuid.UUID `gorm:"type:uuid"`
	ReceiverId uuid.UUID `gorm:"type:uuid"`

	Chat Chat `gorm:"foreignKey:ChatId;references:Id"`
	Text string
	Seen bool `gorm:"default:false;not null"`

	// Quoted reply (#307)
	ReplyToMessageId *uuid.UUID `gorm:"type:uuid"`
	ReplyTo          *Message   `gorm:"foreignKey:ReplyToMessageId;references:Id"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time

	MessageAssets []MessageAsset
}

type MessageAsset struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	MessageId uuid.UUID `gorm:"type:uuid;not null;index:idx_message_id"`
	Url       string    `gorm:"size:255;not null"`

	CreatedAt time.Time
}

type MessageKeyBackup struct {
	Id                uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	AccountId         uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	WrappedKey        string    `gorm:"type:text;not null"`
	WrappingAlgorithm string    `gorm:"type:varchar(100);not null"`
	KeyVersion        int       `gorm:"not null;default:1"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ExerciseTemplate struct {
	Id                    uuid.UUID      `gorm:"primaryKey;type:uuid;not null"`
	NameEn                string         `gorm:"column:name_en;size:100;not null"`
	NameHr                string         `gorm:"column:name_hr;size:100;not null"`
	DescriptionEn         string         `gorm:"column:description_en;size:500;not null"`
	DescriptionHr         string         `gorm:"column:description_hr;size:500;not null"`
	ImageUrl              *string        `gorm:"column:image_url;size:255"`
	Link                  string         `gorm:"size:255;not null"`
	Modality              string         `gorm:"size:50;not null"`
	PrimaryMuscleGroups   pq.StringArray `gorm:"type:text[]"`
	SecondaryMuscleGroups pq.StringArray `gorm:"type:text[]"`
	Equipments            pq.StringArray `gorm:"type:text[]"`
	CreatedBy             *uuid.UUID     `gorm:"type:uuid"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type AccountAsset struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	AccountId uuid.UUID `gorm:"type:uuid;not null;index:idx_account_id"`
	Url       string    `gorm:"size:255;not null"`
	Type      string    `gorm:"size:50;not null"`

	CreatedAt time.Time
}

// Routine = blueprint
type Routine struct {
	Id        uuid.UUID  `gorm:"primaryKey;type:uuid;not null"`
	Title     string     `gorm:"size:50;not null"`
	UserId    *uuid.UUID `gorm:"type:uuid;index;column:user_id"`
	CreatedBy uuid.UUID  `gorm:"type:uuid;not null;index;column:created_by"`
	// ProgramId is set when this routine is a private program-member copy created
	// during program assignment; nil for standalone routines. Program-member copies
	// are excluded from the standalone "My Routines" list/sync (program_id IS NULL).
	ProgramId *uuid.UUID `gorm:"type:uuid;index;column:program_id"`

	Exercises []Exercise `gorm:"foreignKey:RoutineId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// Program = trainer-authored blueprint: an ordered set of Routines + a default
// block duration. Assigned to a client as a private copy.
type Program struct {
	Id            uuid.UUID  `gorm:"primaryKey;type:uuid;not null"`
	Title         string     `gorm:"size:50;not null"`
	Description   *string    `gorm:"size:500;column:description"`
	UserId        *uuid.UUID `gorm:"type:uuid;index;column:user_id"`
	CreatedBy     uuid.UUID  `gorm:"type:uuid;not null;index;column:created_by"`
	DurationWeeks int        `gorm:"not null;column:duration_weeks"`

	WeekTemplates []ProgramWeek `gorm:"foreignKey:ProgramId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// ProgramWeek = one week template (not a calendar week) in a program's
// repeating pattern, ordered by WeekIndex.
type ProgramWeek struct {
	Id                  uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ProgramId           uuid.UUID `gorm:"type:uuid;not null;index;column:program_id"`
	WeekIndex           int       `gorm:"not null;column:week_index"`
	Label               *string   `gorm:"size:100;column:label"`
	LoadModifierPercent *int      `gorm:"column:load_modifier_percent"`
	IsDeload            bool      `gorm:"not null;default:false;column:is_deload"`

	Days []ProgramDay `gorm:"foreignKey:ProgramWeekId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// ProgramDay = a single weekday's slot within a ProgramWeek. A weekday with no
// row is implicitly rest.
type ProgramDay struct {
	Id            uuid.UUID  `gorm:"primaryKey;type:uuid;not null"`
	ProgramWeekId uuid.UUID  `gorm:"type:uuid;not null;index;column:program_week_id"`
	Weekday       int        `gorm:"not null;column:weekday"`
	SlotType      string     `gorm:"type:varchar(10);not null;column:slot_type"`
	RoutineId     *uuid.UUID `gorm:"type:uuid;index;column:routine_id"`
	Notes         *string    `gorm:"size:500;column:notes"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// ProgramAssignment links a client to their private program copy. Synced per-client
// (and per-trainer for adherence).
type ProgramAssignment struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ProgramId uuid.UUID `gorm:"type:uuid;not null;index;column:program_id"`
	ClientId  uuid.UUID `gorm:"type:uuid;not null;index;column:client_id"`
	TrainerId uuid.UUID `gorm:"type:uuid;not null;index;column:trainer_id"`
	Status    string    `gorm:"type:varchar(20);not null;column:status"`

	// Scheduling — populated once the block is generated.
	StartDate        *time.Time `gorm:"type:date;column:start_date"`
	ClientTimezone   string     `gorm:"type:varchar(64);column:client_timezone"`
	WeekdayOverrides *string    `gorm:"type:jsonb;column:weekday_overrides"` // JSON-encoded map[weekday]weekday

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// ScheduledSession = a dated calendar entry. Synced per-client and per-trainer.
type ScheduledSession struct {
	Id                  uuid.UUID  `gorm:"primaryKey;type:uuid;not null"`
	AssignmentId        uuid.UUID  `gorm:"type:uuid;not null;index;column:assignment_id"`
	ClientId            uuid.UUID  `gorm:"type:uuid;not null;index;column:client_id"`
	TrainerId           uuid.UUID  `gorm:"type:uuid;not null;index;column:trainer_id"`
	RoutineId           uuid.UUID  `gorm:"type:uuid;not null;index;column:routine_id"`
	ScheduledDate       time.Time  `gorm:"type:date;not null;column:scheduled_date"`
	Status              string     `gorm:"type:varchar(20);not null;column:status"`
	Notes               *string    `gorm:"size:500;column:notes"`
	LoadModifierPercent *int       `gorm:"column:load_modifier_percent"`
	IsDeload            bool       `gorm:"not null;default:false;column:is_deload"`
	CompletedWorkoutId  *uuid.UUID `gorm:"type:uuid;index;column:completed_workout_id"`
	OriginalDate        *time.Time `gorm:"type:date;column:original_date"`
	ReminderSentAt      *time.Time `gorm:"column:reminder_sent_at"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// PersonalRecord = an append-only "this set beat your previous best" event.
type PersonalRecord struct {
	Id                  uuid.UUID  `gorm:"primaryKey;type:uuid;not null"`
	UserId              uuid.UUID  `gorm:"type:uuid;not null;index;column:user_id"`
	ExerciseTemplateId  uuid.UUID  `gorm:"type:uuid;not null;index;column:exercise_template_id"`
	RecordType          string     `gorm:"type:varchar(30);not null;column:record_type"`
	LoadInGrams         *int       `gorm:"column:load_in_grams"`
	Reps                *int       `gorm:"column:reps"`
	DurationSeconds     *int       `gorm:"column:duration_seconds"`
	DistanceMillimeters *int       `gorm:"column:distance_millimeters"`
	WorkoutId           uuid.UUID  `gorm:"type:uuid;not null;index;column:workout_id"`
	SetId               *uuid.UUID `gorm:"type:uuid;column:set_id"`
	AchievedAt          time.Time  `gorm:"not null;column:achieved_at"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type ProgramAssignmentTrainingMax struct {
	Id                  uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ProgramAssignmentId uuid.UUID `gorm:"type:uuid;not null;index;column:program_assignment_id"`
	RoutineId           uuid.UUID `gorm:"type:uuid;not null;column:routine_id"`
	ExerciseTemplateId  uuid.UUID `gorm:"type:uuid;not null;column:exercise_template_id"`
	LoadInGrams         int       `gorm:"not null;column:load_in_grams"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Workout = log entry
type Workout struct {
	Id          uuid.UUID  `gorm:"primaryKey;type:uuid;not null"`
	Title       string     `gorm:"size:50;not null"`
	Description string     `gorm:"size:500;not null"`
	UserId      uuid.UUID  `gorm:"type:uuid;not null;index;column:user_id"`
	RoutineId   *uuid.UUID `gorm:"type:uuid;index;column:routine_id"`
	StartTime   time.Time
	EndTime     time.Time
	Exercises   []Exercise

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// Unique exercise for every routine/workout
type Exercise struct {
	Id          uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	Index       int       `gorm:"not null"`
	Title       string    `gorm:"size:50;not null"`
	Notes       string    `gorm:"size:500"`
	RestSeconds *int

	RoutineId          *uuid.UUID       `gorm:"type:uuid;index"`
	WorkoutId          *uuid.UUID       `gorm:"type:uuid;index"`
	ExerciseTemplateId uuid.UUID        `gorm:"type:uuid;not null;index"`
	ExerciseTemplate   ExerciseTemplate `gorm:"foreignKey:ExerciseTemplateId;references:Id"`
	Sets               []*Set           `gorm:"foreignKey:ExerciseId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type Set struct {
	Id    uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	Index int       `gorm:"not null"`
	Type  string    `gorm:"type:varchar(20);not null"`

	ExerciseId uuid.UUID `gorm:"type:uuid;not null;index"`

	LoadInGrams           *int `gorm:"column:load_in_grams"`
	Reps                  *int `gorm:"column:reps"`
	DistanceInMillimeters *int `gorm:"column:distance_millimeters"`
	DurationSeconds       *int `gorm:"column:duration_seconds"`
	RPE                   *int `gorm:"column:rpe"`

	PrescriptionTargetType  *string `gorm:"column:prescription_target_type;type:varchar(20)"`
	PrescribedWeightInGrams *int    `gorm:"column:prescribed_weight_in_grams"`
	PrescribedMinReps       *int    `gorm:"column:prescribed_min_reps"`
	PrescribedMaxReps       *int    `gorm:"column:prescribed_max_reps"`
	PrescribedPercent1RM    *int    `gorm:"column:prescribed_percent_1rm"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type ClientBodyMeasurement struct {
	Id               uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ClientId         uuid.UUID `gorm:"type:uuid;not null;index:idx_body_measurements_client_recorded"`
	RecordedBy       uuid.UUID `gorm:"type:uuid;not null"`
	RecordedAt       time.Time `gorm:"not null;index:idx_body_measurements_client_recorded"`
	WeightInGrams    *int
	WaistMillimeters *int
	HipMillimeters   *int
	BodyFatPercent   *float64
	Notes            string `gorm:"size:500"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type ClientReadinessEntry struct {
	Id            uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ClientId      uuid.UUID `gorm:"type:uuid;not null;index:idx_readiness_client_recorded"`
	RecordedBy    uuid.UUID `gorm:"type:uuid;not null"`
	SleepQuality  int       `gorm:"not null"`
	SorenessLevel int       `gorm:"not null"`
	StressLevel   int       `gorm:"not null"`
	EnergyLevel   int       `gorm:"not null"`
	Notes         string    `gorm:"size:500"`
	RecordedAt    time.Time `gorm:"not null;index:idx_readiness_client_recorded"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type ClientGoalPhase struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	ClientId  uuid.UUID `gorm:"type:uuid;not null;index:idx_goal_phase_client_start"`
	CreatedBy uuid.UUID `gorm:"type:uuid;not null"`
	Phase     string    `gorm:"type:varchar(32);not null"`
	StartDate time.Time `gorm:"not null;index:idx_goal_phase_client_start"`
	EndDate   *time.Time
	Notes     string `gorm:"size:500"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// Portfolio models

type TrainerProfile struct {
	Id                     uuid.UUID      `gorm:"primaryKey;type:uuid;not null"`
	TrainerId              uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex"`
	Slug                   string         `gorm:"size:100;not null;uniqueIndex"`
	Headline               string         `gorm:"size:150;default:''"`
	Bio                    string         `gorm:"type:text;default:''"`
	Phone                  string         `gorm:"size:20;default:''"`
	LocationCity           string         `gorm:"size:100;default:''"`
	LocationCountry        string         `gorm:"size:2;default:''"`
	YearsOfExperience      int            `gorm:"default:0"`
	Certifications         pq.StringArray `gorm:"type:text[]"`
	Languages              pq.StringArray `gorm:"type:text[]"`
	WebsiteUrl             string         `gorm:"size:500;default:''"`
	AcceptingClients       bool           `gorm:"not null;default:true"`
	PricePerSession        int            `gorm:"default:0"`
	PricePerMonth          int            `gorm:"default:0"`
	PriceCurrency          string         `gorm:"size:3;not null;default:'EUR'"`
	SessionDurationMinutes int            `gorm:"default:0"`
	IsPublished            bool           `gorm:"not null;default:false"`
	IsFeatured             bool           `gorm:"not null;default:false"`
	IsVerified             bool           `gorm:"not null;default:false"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
	DeletedAt              *time.Time `gorm:"index:idx_trainer_profiles_published"`
}

type TrainerSocialLink struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	TrainerId uuid.UUID `gorm:"type:uuid;not null;index:idx_trainer_social_links_trainer"`
	Platform  string    `gorm:"size:30;not null"`
	Url       string    `gorm:"size:500;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index:idx_trainer_social_links_trainer"`
}

type TrainerTag struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	Slug      string    `gorm:"size:50;not null;uniqueIndex"`
	NameEn    string    `gorm:"column:name_en;size:100;not null"`
	NameHr    string    `gorm:"column:name_hr;size:100;not null"`
	Category  string    `gorm:"size:50;not null"`
	Icon      string    `gorm:"size:50;default:''"`
	SortOrder int       `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type TrainerTagAssignment struct {
	TrainerId uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	TagId     uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	CreatedAt time.Time
}

type TrainerGalleryAsset struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	TrainerId uuid.UUID `gorm:"type:uuid;not null;index:idx_trainer_gallery_assets_trainer"`
	Url       string    `gorm:"size:500;not null"`
	Type      string    `gorm:"size:10;not null;default:'image'"`
	SortOrder int       `gorm:"not null;default:0"`
	Caption   string    `gorm:"size:200;default:''"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type TrainerTestimonial struct {
	Id         uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	TrainerId  uuid.UUID `gorm:"type:uuid;not null;index:idx_trainer_testimonials_trainer"`
	ClientName string    `gorm:"size:100;not null"`
	Quote      string    `gorm:"type:text;not null"`
	PhotoUrl   string    `gorm:"size:500;default:''"`
	SortOrder  int       `gorm:"not null;default:0"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}

type ProfileView struct {
	Id          uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	TrainerId   uuid.UUID `gorm:"type:uuid;not null;index:idx_profile_views_trainer_date"`
	ViewedAt    time.Time `gorm:"not null;index:idx_profile_views_trainer_date"`
	UtmSource   string    `gorm:"size:100;default:''"`
	UtmMedium   string    `gorm:"size:100;default:''"`
	UtmCampaign string    `gorm:"size:100;default:''"`
}

type TrainerSlugHistory struct {
	Id        uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	TrainerId uuid.UUID `gorm:"type:uuid;not null"`
	OldSlug   string    `gorm:"size:100;not null;index:idx_trainer_slug_history_slug"`
	CreatedAt time.Time
}

type AdminAction struct {
	Id         uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	AdminEmail string    `gorm:"size:100;not null;index"`
	ActionType string    `gorm:"type:varchar(50);not null;index"`
	TargetId   uuid.UUID `gorm:"type:uuid;not null;index"`
	TargetType string    `gorm:"type:varchar(50);not null"`
	Metadata   string    `gorm:"type:jsonb"`
	CreatedAt  time.Time `gorm:"index"`
}

type AccountDeletionRecord struct {
	ID           uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	AccountID    uuid.UUID `gorm:"type:uuid;not null;index"`
	AccountType  string    `gorm:"type:varchar(20);not null;index"`
	EmailHash    string    `gorm:"type:char(64);not null;index"` // SHA-256 hex — no plaintext PII
	Status       string    `gorm:"type:varchar(20);not null;index"`
	FailedStep   string    `gorm:"type:varchar(50)"`
	ErrorMessage string    `gorm:"type:varchar(500)"` // capped — avoids unbounded PII from external errors
	RequestedAt  time.Time `gorm:"not null;index"`
	CompletedAt  *time.Time
	PurgeAfter   time.Time `gorm:"not null;index"` // GDPR retention limit
}

// ActivityLog is the append-only client/trainer activity trail (web read path
// only — never part of the mobile UpdatedSince sync). Indexes:
//   - idx_activity_logs_subject_created: per-client keyset feed and the admin
//     "filter by affected user" path (subject_user_id leading) + ordering.
//   - idx_activity_logs_created: the unfiltered admin list ordering.
//   - idx_activity_logs_actor_created: admin "filter by initiator" + ordering.
type ActivityLog struct {
	Id            uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	SubjectUserId uuid.UUID `gorm:"type:uuid;not null;index:idx_activity_logs_subject_created,priority:1"`
	ActorId       uuid.UUID `gorm:"type:uuid;not null;index:idx_activity_logs_actor_created,priority:1"`
	ActorType     string    `gorm:"type:varchar(20);not null"`
	Action        string    `gorm:"type:varchar(20);not null"`
	ResourceType  string    `gorm:"type:varchar(20);not null"`
	ResourceId    uuid.UUID `gorm:"type:uuid;not null"`
	Summary       string    `gorm:"type:varchar(255)"`
	CreatedAt     time.Time `gorm:"not null;index:idx_activity_logs_subject_created,priority:2,sort:desc;index:idx_activity_logs_created,priority:1,sort:desc;index:idx_activity_logs_actor_created,priority:2,sort:desc"`
}
