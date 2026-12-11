package service

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	repository "github.com/suidonx/golang_twitter/internal/repository/sqlc"
)

type GroupService struct {
	queries *repository.Queries
	db      *sql.DB
}

func NewGroupService(q *repository.Queries, db *sql.DB) *GroupService {
	return &GroupService{q, db}
}

func (gs *GroupService) CreateGroup(ctx context.Context, groupName string, userID uuid.UUID) error {
	tx, err := gs.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	qtx := gs.queries.WithTx(tx)

	createGroupParams := repository.CreateGroupParams{Name: groupName, CreatedBy: userID}

	groupID, err := qtx.CreateGroup(ctx, createGroupParams)
	if err != nil {
		return err
	}

	joinGroupParams := repository.JoinGroupParams{
		GroupID: groupID,
		UserID:  userID,
	}

	_, err = qtx.JoinGroup(ctx, joinGroupParams)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (gs *GroupService) ListGroup(ctx context.Context, userID uuid.UUID) ([]repository.ListGroupsRow, error) {
	groups, err := gs.queries.ListGroups(ctx, userID)
	if err != nil {
		return []repository.ListGroupsRow{}, err
	}
	return groups, nil
}

func (gs *GroupService) CreateMessage(ctx context.Context, content string, userID uuid.UUID, groupID uuid.UUID) error {
	createMessageParams := repository.CreateMessageParams{SenderID: userID, GroupID: groupID, Content: content}
	err := gs.queries.CreateMessage(ctx, createMessageParams)
	if err != nil {
		return err
	}

	return nil
}

func (gs *GroupService) ListMessage(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]repository.Message, error) {
	listMessagesByUserIDParams := repository.ListMessagesByUserIDParams{UserID: userID, Limit: limit, Offset: offset}
	messages, err := gs.queries.ListMessagesByUserID(ctx, listMessagesByUserIDParams)
	if err != nil {
		return []repository.Message{}, err
	}
	return messages, nil
}

func (gs *GroupService) JoinGroup(ctx context.Context, userID, groupID uuid.UUID) (bool, error) {
	joinGroupParams := repository.JoinGroupParams{
		GroupID: groupID,
		UserID:  userID,
	}
	rowsAffected, err := gs.queries.JoinGroup(ctx, joinGroupParams)
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

func (gs *GroupService) LeaveGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	leaveGroupParams := repository.LeaveGroupParams{
		GroupID: groupID,
		UserID:  userID,
	}
	err := gs.queries.LeaveGroup(ctx, leaveGroupParams)
	if err != nil {
		return err
	}

	return nil
}
