package session

import (
	"app/internal/repo/queries"
	"context"
	"errors"
)

type sessionContext string

const (
	contextUserSession sessionContext = "user_session"
)

type Session = *queries.Session

func SetContext(ctx context.Context, sess Session) context.Context {
	return context.WithValue(ctx, contextUserSession, sess)
}

func GetContext(ctx context.Context) (Session, error) {
	var sess Session
	var err error
	sess, err = getContextValue[Session](ctx, contextUserSession)
	if err != nil {
		return sess, err
	}
	return sess, nil
}

func getContextValue[T any](ctx context.Context, key sessionContext) (T, error) {
	var typeVal T
	val := ctx.Value(key)
	if val == "" {
		return typeVal, errors.New("missing context value of key")
	}
	typeVal, ok := val.(T)
	if !ok {
		return typeVal, errors.New("invalid context value type")
	}
	return typeVal, nil
}
