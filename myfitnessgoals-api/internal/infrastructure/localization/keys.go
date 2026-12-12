package localization

// Translation keys for push notifications
const (
	// Messages
	KeyNewMessageTitle           = "new_message_title"
	KeyNewMessageFromTrainerBody = "new_message_from_trainer_body"
	KeyNewMessageFromClientBody  = "new_message_from_client_body"
	KeyMessageAttachmentPhoto    = "message_attachment_photo"
	KeyMessageAttachmentVideo    = "message_attachment_video"
	KeyMessageAttachmentVoice    = "message_attachment_voice"
	KeyMessageAttachmentDocument = "message_attachment_document"
	KeyMessageAttachmentGeneric  = "message_attachment_generic"

	// Training contracts
	KeyInviteClientJoinedTitle        = "invite_client_joined_title"
	KeyInviteClientJoinedBody         = "invite_client_joined_body"
	KeyTrainingContractRequestedTitle = "training_contract_requested_title"
	KeyTrainingContractRequestedBody  = "training_contract_requested_body"
	KeyTrainingContractAcceptedTitle  = "training_contract_accepted_title"
	KeyTrainingContractAcceptedBody   = "training_contract_accepted_body"
	KeyTrainingContractCancelledTitle = "training_contract_cancelled_title"
	KeyTrainingContractCancelledBody  = "training_contract_cancelled_body"
	KeyTrainingContractRejectedTitle  = "training_contract_rejected_title"
	KeyTrainingContractRejectedBody   = "training_contract_rejected_body"
	KeyTrainingContractWithdrawnTitle = "training_contract_withdrawn_title"
	KeyTrainingContractWithdrawnBody  = "training_contract_withdrawn_body"
	KeyTrainingContractExpiredTitle   = "training_contract_expired_title"
	KeyTrainingContractExpiredBody    = "training_contract_expired_body"
	KeyMeasurementReminderTitle       = "measurement_reminder_title"
	KeyMeasurementReminderBody        = "measurement_reminder_body"
	KeySessionReminderTitle           = "session_reminder_title"
	KeySessionReminderBody            = "session_reminder_body"

	// Retention notifications (trainer updates, plan changes, contract endings)
	KeyClientWorkoutCompletedTitle           = "client_workout_completed_title"
	KeyClientWorkoutCompletedBody            = "client_workout_completed_body"
	KeyClientMissedSessionTitle              = "client_missed_session_title"
	KeyClientMissedSessionBody               = "client_missed_session_body"
	KeyClientMissedSessionsBody              = "client_missed_sessions_body"
	KeyInactiveClientsSummaryTitle           = "inactive_clients_summary_title"
	KeyInactiveClientsSummaryBodyOne         = "inactive_clients_summary_body_one"
	KeyInactiveClientsSummaryBodyMany        = "inactive_clients_summary_body_many"
	KeyPlanAssignedTitle                     = "plan_assigned_title"
	KeyPlanAssignedBody                      = "plan_assigned_body"
	KeyPlanAssignedBodyGeneric               = "plan_assigned_body_generic"
	KeyPlanUpdatedTitle                      = "plan_updated_title"
	KeyPlanUpdatedBody                       = "plan_updated_body"
	KeyPlanUpdatedBodyGeneric                = "plan_updated_body_generic"
	KeyPlanAssignedBodyTrainer               = "plan_assigned_body_trainer"
	KeyPlanAssignedBodyTrainerGeneric        = "plan_assigned_body_trainer_generic"
	KeyPlanUpdatedBodyTrainer                = "plan_updated_body_trainer"
	KeyPlanUpdatedBodyTrainerGeneric         = "plan_updated_body_trainer_generic"
	KeyContractEndingTitle                   = "contract_ending_title"
	KeyContractEndingBodyDays                = "contract_ending_body_days"
	KeyContractEndingBodyTomorrow            = "contract_ending_body_tomorrow"
	KeyTrainingContractRenewalRequestedTitle = "training_contract_renewal_requested_title"
	KeyTrainingContractRenewalRequestedBody  = "training_contract_renewal_requested_body"
	KeyTrainingContractEndDateChangedTitle   = "training_contract_end_date_changed_title"
	KeyTrainingContractEndDateChangedBody    = "training_contract_end_date_changed_body"
	KeyTrainingContractNowOngoingBody        = "training_contract_now_ongoing_body"
	KeyTrainingContractRenewalCancelledTitle = "training_contract_renewal_cancelled_title"
	KeyTrainingContractRenewalCancelledBody  = "training_contract_renewal_cancelled_body"

	// Routines
	KeyRoutineAssignedTitle               = "routine_assigned_title"
	KeyRoutineAssignedBody                = "routine_assigned_body"
	KeyRoutineAssignedBodyWithTrainerName = "routine_assigned_body_with_trainer_name"

	// Subscriptions
	KeySubscriptionConfirmedTitle = "subscription_confirmed_title"
	KeySubscriptionConfirmedBody  = "subscription_confirmed_body"
	KeySubscriptionRenewedTitle   = "subscription_renewed_title"
	KeySubscriptionRenewedBody    = "subscription_renewed_body"
	KeySubscriptionCancelledTitle = "subscription_cancelled_title"
	KeySubscriptionCancelledBody  = "subscription_cancelled_body"
	KeySubscriptionExpiringTitle  = "subscription_expiring_title"
	KeySubscriptionExpiringBody   = "subscription_expiring_body"
	KeyPaymentSuccessfulTitle     = "payment_successful_title"
	KeyPaymentSuccessfulBody      = "payment_successful_body"
	KeyPaymentFailedTitle         = "payment_failed_title"
	KeyPaymentFailedBody          = "payment_failed_body"

	// Dashboard - Activity titles
	KeyDashboardRoutineCreated   = "dashboard_routine_created"
	KeyDashboardRoutineAssigned  = "dashboard_routine_assigned"
	KeyDashboardProgramAssigned  = "dashboard_program_assigned"
	KeyDashboardClientJoined     = "dashboard_client_joined"
	KeyDashboardClientLeft       = "dashboard_client_left"
	KeyDashboardContractReceived = "dashboard_contract_received"
	KeyDashboardContractAccepted = "dashboard_contract_accepted"
	KeyDashboardContractRejected = "dashboard_contract_rejected"
	KeyDashboardWorkoutCompleted = "dashboard_workout_completed"
	KeyDashboardExerciseCreated  = "dashboard_exercise_created"

	// Dashboard - Activity descriptions
	KeyDashboardRoutineCreatedDesc   = "dashboard_routine_created_desc"
	KeyDashboardRoutineAssignedDesc  = "dashboard_routine_assigned_desc"
	KeyDashboardProgramAssignedDesc  = "dashboard_program_assigned_desc"
	KeyDashboardClientJoinedDesc     = "dashboard_client_joined_desc"
	KeyDashboardClientLeftDesc       = "dashboard_client_left_desc"
	KeyDashboardContractReceivedDesc = "dashboard_contract_received_desc"
	KeyDashboardContractAcceptedDesc = "dashboard_contract_accepted_desc"
	KeyDashboardContractRejectedDesc = "dashboard_contract_rejected_desc"
	KeyDashboardWorkoutCompletedDesc = "dashboard_workout_completed_desc"
	KeyDashboardExerciseCreatedDesc  = "dashboard_exercise_created_desc"

	// Dashboard - Performance labels
	KeyDashboardClientEngagementLabel  = "dashboard_client_engagement_label"
	KeyDashboardClientEngagementDesc   = "dashboard_client_engagement_desc"
	KeyDashboardRetentionRateLabel     = "dashboard_retention_rate_label"
	KeyDashboardRetentionRateDesc      = "dashboard_retention_rate_desc"
	KeyDashboardRoutineCompletionLabel = "dashboard_routine_completion_label"
	KeyDashboardRoutineCompletionDesc  = "dashboard_routine_completion_desc"

	// Dashboard - Upcoming
	KeyDashboardContractExpiring     = "dashboard_contract_expiring"
	KeyDashboardContractExpiringDesc = "dashboard_contract_expiring_desc"
	KeyDashboardPendingContract      = "dashboard_pending_contract"
	KeyDashboardPendingContractDesc  = "dashboard_pending_contract_desc"
	KeyDashboardInactiveClient       = "dashboard_inactive_client"
	KeyDashboardInactiveClientDesc   = "dashboard_inactive_client_desc"
	KeyDashboardUnassignedClient     = "dashboard_unassigned_client"
	KeyDashboardUnassignedClientDesc = "dashboard_unassigned_client_desc"
	KeyDashboardMilestone            = "dashboard_milestone"
	KeyDashboardMilestoneDesc        = "dashboard_milestone_desc"
	KeyDashboardAtRiskAdherence      = "dashboard_at_risk_adherence"
	KeyDashboardAtRiskAdherenceDesc  = "dashboard_at_risk_adherence_desc"

	// Dashboard - Misc
	KeyDashboardActorYou = "dashboard_actor_you"

	// Client Readiness Entries
	KeyReadinessSleepQuality  = "readiness_sleep_quality"
	KeyReadinessSorenessLevel = "readiness_soreness_level"
	KeyReadinessStressLevel   = "readiness_stress_level"
	KeyReadinessEnergyLevel   = "readiness_energy_level"
	KeyReadinessNotes         = "readiness_notes"

	// Readiness score descriptions (1-5 scale labels)
	KeyReadinessScore1 = "readiness_score_1" // Very Poor / Vrlo loše
	KeyReadinessScore2 = "readiness_score_2" // Poor / Loše
	KeyReadinessScore3 = "readiness_score_3" // Average / Prosječno
	KeyReadinessScore4 = "readiness_score_4" // Good / Dobro
	KeyReadinessScore5 = "readiness_score_5" // Excellent / Odlično

	// Analytics Signals - Titles
	KeySignalConsistencyDropTitle    = "signal_consistency_drop_title"
	KeySignalLoadSpikeTitle          = "signal_load_spike_title"
	KeySignalHighMonotonyTitle       = "signal_high_monotony_title"
	KeySignalIntensityDriftTitle     = "signal_intensity_drift_title"
	KeySignalProgressionPlateauTitle = "signal_progression_plateau_title"
	KeySignalPositiveMomentumTitle   = "signal_positive_momentum_title"

	// Analytics Signals - Details
	KeySignalConsistencyDropDetail            = "signal_consistency_drop_detail"
	KeySignalLoadSpikeDetail                  = "signal_load_spike_detail"
	KeySignalHighMonotonyDetail               = "signal_high_monotony_detail"
	KeySignalIntensityDriftDetail             = "signal_intensity_drift_detail"
	KeySignalProgressionPlateauDetail         = "signal_progression_plateau_detail"
	KeySignalProgressionPlateauDetailSingular = "signal_progression_plateau_detail_singular"
	KeySignalProgressionPlateauDetailPlural   = "signal_progression_plateau_detail_plural"
	KeySignalPositiveMomentumDetail           = "signal_positive_momentum_detail"

	// Analytics Granularity Labels
	KeyAnalyticsGranularityDay   = "analytics_granularity_day"
	KeyAnalyticsGranularityWeek  = "analytics_granularity_week"
	KeyAnalyticsGranularityMonth = "analytics_granularity_month"

	// Portfolio Activation Campaign
	KeyPortfolioActivationTitle = "portfolio_activation_title"
	KeyPortfolioActivationBody  = "portfolio_activation_body"
)
