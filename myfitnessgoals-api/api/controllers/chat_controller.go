package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type ChatController struct {
	chatService interfaces.ChatService
	sseService  interfaces.SSEService
	logger      logging.UnifiedLogger
}

func NewChat(
	e *echo.Echo,
	chatService interfaces.ChatService,
	sseService interfaces.SSEService,
	logger logging.UnifiedLogger,
) *ChatController {
	cc := &ChatController{
		chatService: chatService,
		sseService:  sseService,
		logger:      logger,
	}

	base := "/api/v1/chat"

	e.GET(base+"/sse", cc.sseHandler)
	e.GET(base, cc.listChats)
	e.POST(base, cc.createChat)
	return cc
}

// listChats returns one keyset-paginated page of the current user's
// conversations with the counterparty, last message, and unread count resolved
// server-side. Accepts ?limit= and an opaque ?cursor=. This is the web read
// path; mobile continues to use the delta-sync endpoints.
func (cc *ChatController) listChats(c echo.Context) error {
	ctx := c.Request().Context()

	// An unparseable limit falls through to the service default (limit = 0).
	limit := 0
	if raw := c.QueryParam("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}

	page, err := cc.chatService.ListForCurrentUser(ctx, c.QueryParam("cursor"), limit)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, page)
}

func (cc *ChatController) createChat(c echo.Context) error {
	var request requests.CreateChatRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	command := request.ToCreateChatCommand()

	chatId, err := cc.chatService.Create(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]any{
		"chat_id": chatId,
	})
}

func (cc *ChatController) sseHandler(c echo.Context) error {
	ctx := c.Request().Context()
	cc.logger.InfoContext(ctx, "sseHandler started")

	eventChan, err := cc.sseService.StreamMessages(ctx)
	if err != nil {
		cc.logger.ErrorContext(ctx, "Error starting SSE stream", zap.Error(err))
		return err
	}

	setSSEResponseHeaders(c)

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	setDeadline := func() {
		if cn, ok := c.Response().Writer.(interface {
			SetWriteDeadline(time.Time) error
		}); ok {
			_ = cn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		}
	}

	cc.logger.InfoContext(ctx, "Entering notification listening loop...")

	for {
		select {
		case <-ctx.Done():
			cc.logger.InfoContext(ctx, "Context cancelled, exiting SSE handler")
			return nil

		case <-ticker.C:
			setDeadline()
			_, err := c.Response().Write([]byte(": ping\n\n"))
			if err != nil {
				cc.logger.ErrorContext(ctx, "Client disconnected (ping failed)", zap.Error(err))
				return nil
			}
			c.Response().Flush()

		case event, ok := <-eventChan:
			if !ok {
				cc.logger.InfoContext(ctx, "Event channel closed, exiting SSE handler")
				return nil
			}

			var sseData string
			switch event.Type {
			case interfaces.SSEEventSeen:
				payload, err := json.Marshal(event.Seen)
				if err != nil {
					cc.logger.WarnContext(ctx, "Error marshaling SSE seen data", zap.Error(err))
					continue
				}
				sseData = fmt.Sprintf("event: %s\ndata: %s\n\n", interfaces.SSEEventSeen, payload)
			case interfaces.SSEEventDeleted:
				// Same shape as a message, with deleted_at set, so older clients that
				// ignore the event name still replace the message instead of breaking.
				payload, err := json.Marshal(event.Message)
				if err != nil {
					cc.logger.WarnContext(ctx, "Error marshaling SSE deleted data", zap.Error(err))
					continue
				}
				sseData = fmt.Sprintf("event: %s\ndata: %s\n\n", interfaces.SSEEventDeleted, payload)
			default:
				payload, err := json.Marshal(event.Message)
				if err != nil {
					cc.logger.WarnContext(ctx, "Error marshaling SSE data", zap.Error(err))
					continue
				}
				sseData = fmt.Sprintf("data: %s\n\n", payload)
			}

			setDeadline()
			if _, err := c.Response().Write([]byte(sseData)); err != nil {
				cc.logger.ErrorContext(ctx, "Client disconnected (write failed)", zap.Error(err))
				return nil
			}
			c.Response().Flush()
			cc.logger.InfoContext(ctx, "SSE data flushed successfully")
		}
	}
}

func setSSEResponseHeaders(c echo.Context) {
	c.Response().Header().Set("Content-Type", "text/event-stream")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Connection", "keep-alive")
	c.Response().Header().Set("Content-Encoding", "none")
	c.Response().Header().Set("X-Accel-Buffering", "no") // This is needed for Nginx to let the message through
	c.Response().WriteHeader(http.StatusOK)
}
