package controllers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type TrainingContractController struct {
	service interfaces.TrainingContractService
}

func NewTrainingContract(e *echo.Echo, service interfaces.TrainingContractService) *TrainingContractController {
	handler := &TrainingContractController{
		service: service,
	}

	pathPrefix := "/api/v1/trainingcontract"

	e.GET(pathPrefix, handler.getPaginatedTrainingContracts)
	e.POST(pathPrefix+"/new", handler.newTrainingContract)
	e.PATCH(pathPrefix+"/:training_contract_id/accept", handler.acceptTrainingContract)
	e.PATCH(pathPrefix+"/:training_contract_id/cancel", handler.cancelTrainingContract)
	e.PATCH(pathPrefix+"/:training_contract_id/reject", handler.rejectTrainingContract)
	e.PATCH(pathPrefix+"/:training_contract_id/withdraw", handler.withdrawTrainingContract)
	e.POST(pathPrefix+"/:training_contract_id/renew", handler.renewTrainingContract)
	e.PATCH(pathPrefix+"/:training_contract_id/end-date", handler.changeTrainingContractEndDate)

	return handler
}

func (tc *TrainingContractController) withdrawTrainingContract(c echo.Context) error {
	trainingContractId, err := uuid.Parse(c.Param("training_contract_id"))
	if err != nil {
		return errors.NewInvalidUUIDError("training_contract_id", err)
	}

	command := &commands.WithdrawTrainingContractCommand{
		TrainingContractId: trainingContractId,
	}

	if err := tc.service.Withdraw(c.Request().Context(), command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (tc *TrainingContractController) newTrainingContract(c echo.Context) error {
	var request requests.NewTrainingContractRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	command := request.ToNewTrainingContractCommand()

	if err := tc.service.New(ctx, command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (tc *TrainingContractController) acceptTrainingContract(c echo.Context) error {
	trainingContractIdStr := c.Param("training_contract_id")

	trainingContractId, err := uuid.Parse(trainingContractIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("training_contract_id", err)
	}

	command := &commands.AcceptTrainingContractCommand{
		TrainingContractId: trainingContractId,
	}

	ctx := c.Request().Context()

	err = tc.service.Accept(ctx, command)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (tc *TrainingContractController) cancelTrainingContract(c echo.Context) error {
	trainingContractIdStr := c.Param("training_contract_id")

	trainingContractId, err := uuid.Parse(trainingContractIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("training_contract_id", err)
	}

	command := &commands.CancelTrainingContractCommand{
		TrainingContractId: trainingContractId,
	}

	ctx := c.Request().Context()

	if err := tc.service.Cancel(ctx, command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (tc *TrainingContractController) rejectTrainingContract(c echo.Context) error {
	trainingContractIdStr := c.Param("training_contract_id")

	trainingContractId, err := uuid.Parse(trainingContractIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("training_contract_id", err)
	}

	command := &commands.RejectTrainingContractCommand{
		TrainingContractId: trainingContractId,
	}

	ctx := c.Request().Context()

	if err := tc.service.Reject(ctx, command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (tc *TrainingContractController) getPaginatedTrainingContracts(c echo.Context) error {
	var request requests.PaginationRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	response, err := tc.service.GetPaginated(
		ctx,
		request.GetPage(),
		request.GetPageSize(),
		request.GetSearch(),
		request.GetStatus(),
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response)
}

func (tc *TrainingContractController) renewTrainingContract(c echo.Context) error {
	trainingContractId, err := uuid.Parse(c.Param("training_contract_id"))
	if err != nil {
		return errors.NewInvalidUUIDError("training_contract_id", err)
	}

	var request requests.RenewTrainingContractRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	renewal, err := tc.service.Renew(c.Request().Context(), &commands.RenewTrainingContractCommand{
		TrainingContractId: trainingContractId,
		EndDate:            request.EndDate,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, renewal)
}

func (tc *TrainingContractController) changeTrainingContractEndDate(c echo.Context) error {
	trainingContractId, err := uuid.Parse(c.Param("training_contract_id"))
	if err != nil {
		return errors.NewInvalidUUIDError("training_contract_id", err)
	}

	var request requests.ChangeTrainingContractEndDateRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	contract, err := tc.service.ChangeEndDate(c.Request().Context(), &commands.ChangeTrainingContractEndDateCommand{
		TrainingContractId: trainingContractId,
		EndDate:            request.EndDate,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, contract)
}
