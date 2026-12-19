package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	entityv1 "github.com/JiffyCRM/entity/api/entity/v1"
	"github.com/JiffyCRM/entity/internal/auth"
	"github.com/JiffyCRM/entity/internal/store"
)

type PermissionChecker interface {
	CheckPermission(ctx context.Context, organizationID, internalID uuid.UUID, code string) (bool, error)
}

type EntityService struct {
	entityv1.UnimplementedEntityServiceServer

	store      store.Store
	permClient PermissionChecker
	audit      AuditLogger
	logger     *slog.Logger
}

func New(st store.Store, permClient PermissionChecker, auditLogger AuditLogger, logger *slog.Logger) *EntityService {
	return &EntityService{
		store:      st,
		permClient: permClient,
		audit:      auditLogger,
		logger:     logger,
	}
}

func currentUserID(ctx context.Context) (uuid.UUID, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return uuid.Nil, status.Error(codes.Unauthenticated, "x-user-id metadata is required")
	}
	return userID, nil
}

func (s *EntityService) authorize(ctx context.Context, organizationID, userID uuid.UUID, code string) error {
	allowed, err := s.permClient.CheckPermission(ctx, organizationID, userID, code)
	if err != nil {
		return status.Error(codes.Internal, "permission check failed")
	}
	if !allowed {
		return status.Errorf(codes.PermissionDenied, "missing permission %q", code)
	}
	return nil
}

func (s *EntityService) mapStoreError(method string, err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, store.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, "already exists")
	default:
		s.logger.Error("entity store error", "method", method, "error", err)
		return status.Error(codes.Internal, "internal error")
	}
}
