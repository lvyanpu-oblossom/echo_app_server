package model

import (
	"context"
	"echo_app_golang/util"
	"time"

	"github.com/uptrace/bun"
)

type ConversationsRounds struct {
	bun.BaseModel `bun:"table:conversations_rounds"`

	Id           int64     `bun:"id,pk,autoincrement"`
	UserId       string    `bun:"user_id"`
	WorkId       int64     `bun:"work_id"`
	TotalRounds  int       `bun:"total_rounds"`
	UnlockRounds int       `bun:"unlock_rounds"`
	CreatedAt    time.Time `bun:"created_at"`
	UpdatedAt    time.Time `bun:"updated_at"`
}

func GetConversationsRounds(db *bun.DB, ctx context.Context, userId string, workId int64) (*ConversationsRounds, error) {
	rounds := &ConversationsRounds{}
	err := db.NewSelect().Model(rounds).Where("user_id = ?", userId).Where("work_id = ?", workId).Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return rounds, nil
}

func GetUnlockRound(db *bun.DB, ctx context.Context, userId string, workId int64) (int, error) {
	round := &ConversationsRounds{}
	err := db.NewSelect().Model(round).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Scan(ctx)
	if err != nil {
		return 0, util.ParseDBQueryError(err)
	}
	return round.UnlockRounds, nil
}

func IncrConversationsRounds(db *bun.DB, ctx context.Context, userId string, workId int64) error {
	rounds, err := GetConversationsRounds(db, ctx, userId, workId)
	if util.ParseDBQueryError(err) != nil {
		return util.ParseDBQueryError(err)
	}
	if rounds == nil {
		rounds = &ConversationsRounds{
			UserId:       userId,
			WorkId:       workId,
			TotalRounds:  1,
			UnlockRounds: 0,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		_, err := db.NewInsert().Model(rounds).Exec(ctx)
		return util.ParseDBQueryError(err)
	} else {
		_, err := db.NewUpdate().Model((*ConversationsRounds)(nil)).Where("user_id = ?", userId).
			Where("work_id = ?", workId).
			Set("total_rounds = total_rounds + 1").
			Exec(ctx)
		return util.ParseDBQueryError(err)
	}
}

func IncrConversationsRoundsAndUnlockRounds(db *bun.DB, ctx context.Context, userId string, workId int64, unlockRounds int) error {
	rounds, err := GetConversationsRounds(db, ctx, userId, workId)
	if util.ParseDBQueryError(err) != nil {
		return util.ParseDBQueryError(err)
	}
	if rounds == nil {
		rounds = &ConversationsRounds{
			UserId:       userId,
			WorkId:       workId,
			TotalRounds:  1,
			UnlockRounds: unlockRounds,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		_, err := db.NewInsert().Model(rounds).Exec(ctx)
		return util.ParseDBQueryError(err)
	} else {
		_, err := db.NewUpdate().Model((*ConversationsRounds)(nil)).Where("user_id = ?", userId).
			Where("work_id = ?", workId).
			//Set("total_rounds = total_rounds + 1").
			Set("unlock_rounds = ?", unlockRounds).
			Exec(ctx)
		return util.ParseDBQueryError(err)
	}
}
