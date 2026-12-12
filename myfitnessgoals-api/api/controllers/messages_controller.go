package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type MessagesController struct {
	messageService interfaces.MessagesService
}

func NewMessages(
	e *echo.Echo,
	messageService interfaces.MessagesService,
) *MessagesController {
	handler := &MessagesController{
		messageService: messageService,
	}

	base := "/api/v1/messages"

	e.POST(base, handler.createMessage)
	e.POST(base+"/with-attachment", handler.createMessageWithAttachment)
	e.POST(base+"/attachment-uploads", handler.createAttachmentUploads)
	e.GET(base+"/old", handler.getOlder)
	e.POST(base+"/upload-asset", handler.uploadMesageAsset)
	e.PUT(base+"/:message_id/seen", handler.markMessageAsSeen)
	e.PUT(base+"/chats/:chat_id/seen", handler.markChatMessagesAsSeen)
	e.DELETE(base+"/:message_id", handler.deleteMessage)

	return handler
}

func (mc *MessagesController) createMessage(c echo.Context) error {
	var request requests.CreateMessageRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	command := request.ToCreateMessageCommand()

	id, err := mc.messageService.CreateMessage(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]string{"message_id": id.String()})
}

func (mc *MessagesController) getOlder(c echo.Context) error {
	chatIdStr := c.QueryParam("chat_id")

	chatId, err := uuid.Parse(chatIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("chat_id", err)
	}

	createdAtStr := c.QueryParam("created_at")

	createdAt, err := strconv.ParseInt(createdAtStr, 10, 64)
	if err != nil {
		return errors.NewValidationError(
			errors.ErrInvalidDateFormat,
			"invalid_created_at_format",
			map[string]interface{}{"field": "created_at"},
		)
	}

	ctx := c.Request().Context()
	createdAtTime := time.Unix(0, createdAt*int64(time.Millisecond))

	command := &commands.GetOlderMessagesCommand{ChatId: chatId, CreatedAt: createdAtTime}

	msgs, err := mc.messageService.GetOlderMessages(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, msgs)
}

func (mc *MessagesController) createMessageWithAttachment(c echo.Context) error {
	// Large video attachments can exceed the global Read/Write timeouts while the
	// multipart body is received and streamed to object storage, which would abort
	// the request and surface as a 502. Extend the deadlines for this handler.
	extendUploadDeadline(c)

	var request requests.CreateMessageWithAttachmentRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	// Parse the command
	command, err := request.ToCreateMessageWithAttachmentCommand()
	if err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	// Get multiple files if provided (optional)
	// MultipartForm() parses the entire form including multiple files
	form, err := c.MultipartForm()
	if err == nil && form != nil && form.File != nil {
		// Files were provided - can be under "files[]" or "file" keys
		files := form.File["files[]"]
		if len(files) == 0 {
			// Try singular "file" key for backward compatibility
			files = form.File["file"]
		}
		command.Files = files
	}
	// If err != nil or no files, command.Files will be nil/empty, which is acceptable

	id, err := mc.messageService.CreateMessageWithAttachment(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]string{"message_id": id.String()})
}

// createAttachmentUploads returns upload URLs for a message's files (#325).
// The app PUTs each file to its URL, then sends the message with the keys in
// attachment_keys. Large videos skip the API and its proxies this way.
func (mc *MessagesController) createAttachmentUploads(c echo.Context) error {
	var request requests.CreateAttachmentUploadsRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	uploads, err := mc.messageService.CreateAttachmentUploads(c.Request().Context(), request.ToCommand())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, uploads)
}

func (mc *MessagesController) uploadMesageAsset(c echo.Context) error {
	// A standalone asset upload can also be a large video; extend the deadlines
	// before reading the multipart body so large files are not aborted as a 502.
	extendUploadDeadline(c)

	messageIdStr := c.FormValue("message_id")

	id, err := uuid.Parse(messageIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("message_id", err)
	}

	file, err := c.FormFile("file")
	if err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	cmd := &commands.UploadAssetCommand{File: file, Id: id}
	ctx := c.Request().Context()

	asset, err := mc.messageService.UploadMessageAsset(ctx, cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, asset)
}

func (mc *MessagesController) markMessageAsSeen(c echo.Context) error {
	messageIdStr := c.Param("message_id")

	messageId, err := uuid.Parse(messageIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("message_id", err)
	}

	ctx := c.Request().Context()

	if err := mc.messageService.MarkMessageAsSeen(ctx, messageId); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

// deleteMessage deletes a message the current user sent (#314).
// 204 on success (also when it was already deleted), 403 for someone else's
// message, 404 when it doesn't exist.
func (mc *MessagesController) deleteMessage(c echo.Context) error {
	messageId, err := uuid.Parse(c.Param("message_id"))
	if err != nil {
		return errors.NewInvalidUUIDError("message_id", err)
	}

	if err := mc.messageService.DeleteMessage(c.Request().Context(), messageId); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (mc *MessagesController) markChatMessagesAsSeen(c echo.Context) error {
	chatIdStr := c.Param("chat_id")

	chatId, err := uuid.Parse(chatIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("chat_id", err)
	}

	ctx := c.Request().Context()

	if err := mc.messageService.MarkChatMessagesAsSeen(ctx, chatId); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}
