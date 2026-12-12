package controllers

import (
	"net/http"

	"myfitnessgoals-api/internal/application/interfaces"

	"github.com/labstack/echo/v4"
)

type PersonalRecordController struct {
	personalRecordService interfaces.PersonalRecordService
}

func NewPersonalRecord(
	e *echo.Echo,
	personalRecordService interfaces.PersonalRecordService,
) *PersonalRecordController {
	handler := &PersonalRecordController{
		personalRecordService: personalRecordService,
	}

	e.GET("/api/v1/personal-records", handler.getAllCurrentBests)

	return handler
}

func (pc *PersonalRecordController) getAllCurrentBests(c echo.Context) error {
	ctx := c.Request().Context()

	records, err := pc.personalRecordService.GetAllCurrentBests(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, records)
}
