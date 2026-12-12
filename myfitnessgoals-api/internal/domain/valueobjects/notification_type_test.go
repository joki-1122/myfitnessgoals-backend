package valueobjects

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNotificationTypesFor(t *testing.T) {
	assert.Equal(t, []NotificationType{
		NotificationClientWorkoutCompleted,
		NotificationClientMissedSession,
		NotificationInactiveClientsSummary,
		NotificationContractEnding,
	}, NotificationTypesFor("trainer"))
	assert.Equal(t, []NotificationType{NotificationPlanUpdated, NotificationContractEnding}, NotificationTypesFor("client"))
	assert.Empty(t, NotificationTypesFor("admin"))
}

func TestNotificationTypesFor_ReturnsCopy(t *testing.T) {
	types := NotificationTypesFor("client")
	types[0] = "mutated"
	assert.Equal(t, NotificationPlanUpdated, NotificationTypesFor("client")[0])
}

func TestNotificationType_AppliesTo(t *testing.T) {
	assert.True(t, NotificationClientMissedSession.AppliesTo("trainer"))
	assert.False(t, NotificationClientMissedSession.AppliesTo("client"))
	assert.True(t, NotificationPlanUpdated.AppliesTo("client"))
	assert.False(t, NotificationPlanUpdated.AppliesTo("trainer"))
	assert.True(t, NotificationContractEnding.AppliesTo("trainer"))
	assert.True(t, NotificationContractEnding.AppliesTo("client"))
	assert.False(t, NotificationType("bogus").AppliesTo("trainer"))
}

func TestNotificationType_DefaultEnabled(t *testing.T) {
	assert.False(t, NotificationInactiveClientsSummary.DefaultEnabled(), "summary is opt-in")
	for _, nt := range []NotificationType{
		NotificationClientWorkoutCompleted,
		NotificationClientMissedSession,
		NotificationPlanUpdated,
		NotificationContractEnding,
	} {
		assert.True(t, nt.DefaultEnabled(), string(nt))
	}
}
