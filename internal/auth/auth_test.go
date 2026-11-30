package auth

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestUnaryServerInterceptorHealthExempt(t *testing.T) {
	var called bool
	interceptor := UnaryServerInterceptor()
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: "/grpc.health.v1.Health/Check",
	}, func(ctx context.Context, _ any) (any, error) {
		called = true
		if _, ok := UserIDFromContext(ctx); ok {
			t.Fatal("health method should not require user id")
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("health interceptor error = %v", err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestUnaryServerInterceptorValid(t *testing.T) {
	userID := uuid.New()

	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataKey, userID.String()))
	interceptor := UnaryServerInterceptor()
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/entity.v1.EntityService/CreateEntity",
	}, func(ctx context.Context, _ any) (any, error) {
		id, ok := UserIDFromContext(ctx)
		if !ok {
			t.Fatal("user id not in context")
		}
		if id != userID {
			t.Fatalf("user id = %s, want %s", id, userID)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("valid interceptor error = %v", err)
	}
}

func TestUnaryServerInterceptorMissing(t *testing.T) {
	interceptor := UnaryServerInterceptor()
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: "/entity.v1.EntityService/CreateEntity",
	}, func(ctx context.Context, _ any) (any, error) {
		return nil, nil
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("status = %s, want Unauthenticated", status.Code(err))
	}
}

func TestUnaryServerInterceptorInvalidUUID(t *testing.T) {
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataKey, "not-a-uuid"))
	interceptor := UnaryServerInterceptor()
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/entity.v1.EntityService/CreateEntity",
	}, func(ctx context.Context, _ any) (any, error) {
		return nil, nil
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("status = %s, want Unauthenticated", status.Code(err))
	}
}
