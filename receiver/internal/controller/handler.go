package controller

import (
	"errors"
	"mime/multipart"
	"net/http"

	"go.uber.org/zap"
)

type Service interface {
	UploadFile(file multipart.File, header *multipart.FileHeader) error
}

type Handler struct {
	logger  *zap.Logger
	srv     *http.Server
	service Service
}

func NewHandler(logger *zap.Logger, service Service) *Handler {
	mux := http.NewServeMux()

	h := &Handler{
		logger:  logger,
		service: service,
		srv: &http.Server{
			Addr:    ":8080",
			Handler: mux,
		},
	}

	mux.HandleFunc("/upload", h.UploadFile)

	return h
}

func (h *Handler) ListenAndServe() {
	h.logger.Info("Server running on", zap.String("addr", h.srv.Addr))

	if err := h.srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		h.logger.Error("Failed to start server", zap.Error(err))
	}
}
