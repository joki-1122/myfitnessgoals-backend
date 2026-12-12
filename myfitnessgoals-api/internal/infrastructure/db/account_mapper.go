package db

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func toDbAccount(account *entities.Account) *Account {
	dbAcc := Account{
		Id:                       account.Id,
		Email:                    string(account.Email),
		IsEmailConfirmed:         account.IsEmailConfirmed,
		PasswordHash:             string(account.PasswordHash),
		Type:                     account.Type,
		CreatedAt:                account.CreatedAt,
		UpdatedAt:                account.UpdatedAt,
		LastActiveAt:             account.LastActiveAt,
		DeletedAt:                account.DeletedAt,
		FcmToken:                 account.FcmToken,
		FcmTokenTime:             account.FcmTokenTime,
		DeviceLanguage:           account.DeviceLanguage,
		UnitSystem:               account.UnitSystem,
		HasFreeAccess:            account.HasFreeAccess,
		CanViewInternalTrainers:  account.CanViewInternalTrainers,
		StripeCustomerId:         account.StripeCustomerId,
		Country:                  account.Country,
		TermsAcceptedAt:          account.TermsAcceptedAt,
		PrivacyAcceptedAt:        account.PrivacyAcceptedAt,
		TermsVersion:             account.TermsVersion,
		PrivacyVersion:           account.PrivacyVersion,
		HealthDataConsentAt:      account.HealthDataConsentAt,
		HealthDataConsentVersion: account.HealthDataConsentVersion,

		ConfirmationEmailSentAt:   account.ConfirmationEmailSentAt,
		ConfirmationRemindersSent: account.ConfirmationRemindersSent,
	}

	return &dbAcc
}

func toAccount(dbAccount *Account) *entities.Account {
	if dbAccount == nil {
		return nil
	}

	acc := entities.Account{
		Id:                        dbAccount.Id,
		Email:                     valueobjects.Email(dbAccount.Email),
		IsEmailConfirmed:          dbAccount.IsEmailConfirmed,
		PasswordHash:              valueobjects.PasswordHash(dbAccount.PasswordHash),
		Type:                      dbAccount.Type,
		CreatedAt:                 dbAccount.CreatedAt,
		UpdatedAt:                 dbAccount.UpdatedAt,
		LastActiveAt:              dbAccount.LastActiveAt,
		DeletedAt:                 dbAccount.DeletedAt,
		FcmToken:                  dbAccount.FcmToken,
		FcmTokenTime:              dbAccount.FcmTokenTime,
		DeviceLanguage:            dbAccount.DeviceLanguage,
		UnitSystem:                dbAccount.UnitSystem,
		Assets:                    toAccountAssets(dbAccount.AccountAssets),
		HasFreeAccess:             dbAccount.HasFreeAccess,
		CanViewInternalTrainers:   dbAccount.CanViewInternalTrainers,
		StripeCustomerId:          dbAccount.StripeCustomerId,
		Country:                   dbAccount.Country,
		TermsAcceptedAt:           dbAccount.TermsAcceptedAt,
		PrivacyAcceptedAt:         dbAccount.PrivacyAcceptedAt,
		TermsVersion:              dbAccount.TermsVersion,
		PrivacyVersion:            dbAccount.PrivacyVersion,
		HealthDataConsentAt:       dbAccount.HealthDataConsentAt,
		HealthDataConsentVersion:  dbAccount.HealthDataConsentVersion,
		ConfirmationEmailSentAt:   dbAccount.ConfirmationEmailSentAt,
		ConfirmationRemindersSent: dbAccount.ConfirmationRemindersSent,
	}

	return &acc
}

func toDbAccountAsset(accountAsset *entities.AccountAsset) AccountAsset {
	dbAcc := AccountAsset{
		Id:        accountAsset.Id,
		AccountId: accountAsset.AccountId,
		Url:       accountAsset.Url,
		Type:      string(accountAsset.Type),
		CreatedAt: accountAsset.CreatedAt,
	}

	return dbAcc
}

func toAccountAsset(dbAccountAsset *AccountAsset) entities.AccountAsset {
	acc := entities.AccountAsset{
		Id:        dbAccountAsset.Id,
		AccountId: dbAccountAsset.AccountId,
		Url:       dbAccountAsset.Url,
		Type:      valueobjects.AccountAssetType(dbAccountAsset.Type),
		CreatedAt: dbAccountAsset.CreatedAt,
	}

	return acc
}

func toAccountAssets(dbAccountAssets []AccountAsset) []entities.AccountAsset {
	if dbAccountAssets == nil {
		return make([]entities.AccountAsset, 0)
	}
	accountAssets := make([]entities.AccountAsset, len(dbAccountAssets))
	for i, dbAccountAsset := range dbAccountAssets {
		accountAssets[i] = toAccountAsset(&dbAccountAsset)
	}

	return accountAssets
}
