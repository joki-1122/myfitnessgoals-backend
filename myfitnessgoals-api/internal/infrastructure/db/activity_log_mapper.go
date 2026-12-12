package db

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func toDbActivityLog(log *entities.ActivityLog) ActivityLog {
	return ActivityLog{
		Id:            log.Id,
		SubjectUserId: log.SubjectUserId,
		ActorId:       log.ActorId,
		ActorType:     log.ActorType,
		Action:        string(log.Action),
		ResourceType:  string(log.ResourceType),
		ResourceId:    log.ResourceId,
		Summary:       log.Summary,
		CreatedAt:     log.CreatedAt,
	}
}

func toActivityLog(dbLog *ActivityLog) entities.ActivityLog {
	return entities.ActivityLog{
		Id:            dbLog.Id,
		SubjectUserId: dbLog.SubjectUserId,
		ActorId:       dbLog.ActorId,
		ActorType:     dbLog.ActorType,
		Action:        valueobjects.ActivityAction(dbLog.Action),
		ResourceType:  valueobjects.ActivityResourceType(dbLog.ResourceType),
		ResourceId:    dbLog.ResourceId,
		Summary:       dbLog.Summary,
		CreatedAt:     dbLog.CreatedAt,
	}
}

func toActivityLogs(dbLogs []ActivityLog) []entities.ActivityLog {
	logs := make([]entities.ActivityLog, 0, len(dbLogs))
	for i := range dbLogs {
		logs = append(logs, toActivityLog(&dbLogs[i]))
	}
	return logs
}
