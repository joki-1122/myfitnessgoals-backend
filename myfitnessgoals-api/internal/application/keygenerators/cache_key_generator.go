package keygenerators

import (
	"fmt"

	"github.com/google/uuid"
)

func GenerateForSSESession(userId uuid.UUID) string {
	return fmt.Sprintf("sse_session_%s", userId)
}

func GenerateForUserName(userId uuid.UUID) string {
	return fmt.Sprintf("user_name_%s", userId)
}
