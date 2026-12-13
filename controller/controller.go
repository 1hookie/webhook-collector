package controller

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"webhooks/domain"

	"github.com/labstack/echo/v4"

	"webhooks/model"
)

type HookService interface {
	CreateHook(context.Context) (domain.Hook, error)
	HookExists(context.Context, string) (bool, error)
	AddRequest(context.Context, string, domain.WebhookRequest) error
	ListRequests(context.Context, string) ([]domain.WebhookRequest, error)
}

type Handler struct {
	baseURL string
	svc     HookService
}

func NewHandler(svc HookService, baseURL string) (*Handler, error) {
	switch {
	case svc == nil:
		return nil, errors.New("service is nil")
	case baseURL == "":
		return nil, errors.New("baseURL is empty")
	}
	return &Handler{svc: svc, baseURL: baseURL}, nil
}

type CreateHookResponse struct {
	Status bool   `json:"status"`
	ID     string `json:"id"`
	URL    string `json:"url"`
}

func hookNotFound(c echo.Context) error {
	return c.JSON(http.StatusNotFound, echo.Map{
		"status": false,
		"error":  "hook not found",
	})
}

// CreateHook — POST /api/v1/hooks
func (h *Handler) CreateHook(c echo.Context) error {
	hook, err := h.svc.CreateHook(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, CreateHookResponse{
		Status: true,
		ID:     hook.ID,
		URL:    model.HookURL(h.baseURL, hook.ID),
	})
}

// собирает запрос, сохраняет, отвечает 200.
func (h *Handler) CatchHook(c echo.Context) error {
	hookID := c.Param("hookId")

	exists, err := h.svc.HookExists(c.Request().Context(), hookID)
	if err != nil {
		return err
	}
	if !exists {
		return hookNotFound(c)
	}

	r := c.Request()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status": false,
			"error":  "cannot read body",
		})
	}

	headers := make(map[string]string, len(r.Header)+1)
	for name, values := range r.Header {
		headers[name] = strings.Join(values, ", ")
	}
	headers["Host"] = r.Host

	req := domain.WebhookRequest{
		Method:     r.Method,
		Path:       r.URL.RequestURI(),
		Headers:    headers,
		Body:       string(body),
		IP:         c.RealIP(),
		ReceivedAt: time.Now(),
	}

	if err := h.svc.AddRequest(c.Request().Context(), hookID, req); err != nil {
		if errors.Is(err, domain.ErrHookNotFound) {
			return hookNotFound(c)
		}
		return err
	}
	return c.JSON(http.StatusOK, echo.Map{"status": true})
}

func (h *Handler) GetRequests(c echo.Context) error {
	requests, err := h.svc.ListRequests(
		c.Request().Context(),
		c.Param("id"),
	)
	if err != nil {
		if errors.Is(err, domain.ErrHookNotFound) {
			return hookNotFound(c)
		}
		return err
	}

	response := make([]model.WebhookRequest, 0, len(requests))
	for _, req := range requests {
		response = append(response, model.WebhookRequest{
			Method:     req.Method,
			Path:       req.Path,
			Headers:    req.Headers,
			Body:       req.Body,
			IP:         req.IP,
			ReceivedAt: req.ReceivedAt,
		})
	}

	return c.JSON(http.StatusOK, response)
}
