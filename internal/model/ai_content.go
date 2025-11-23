package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type AIContent struct {
	bun.BaseModel `bun:"table:ai_content"`

	Id            int64          `bun:"id,pk,autoincrement"`
	Likes         int            `bun:"likes"`
	ParentInputId int            `bun:"parent_input_id"`
	Type          string         `bun:"column:type"`
	Status        string         `bun:"status"`
	Response      sql.NullString `bun:"response"`
	Request       sql.NullString `bun:"request"`
	Extra         sql.NullString `bun:"extra"`
	CreatedAt     time.Time      `bun:"create_at"`
	UpdatedAt     time.Time      `bun:"update_at"`
	ModelName     string         `bun:"model_name"`
}

func CreateAIContent(db *bun.DB, ctx context.Context, fields *AIContent) (*AIContent, error) {
	content := &AIContent{
		ParentInputId: fields.ParentInputId,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Type:          fields.Type,
		ModelName:     fields.ModelName,
	}

	if fields.Status != "" {
		content.Status = fields.Status
	}

	if fields.ParentInputId != 0 {
		content.ParentInputId = fields.ParentInputId
	}

	if fields.Response.Valid {
		content.Response = sql.NullString{String: fields.Response.String, Valid: true}
	}

	if fields.Request.Valid {
		content.Request = sql.NullString{String: fields.Request.String, Valid: true}
	}

	if fields.Extra.Valid {
		content.Extra = sql.NullString{String: fields.Extra.String, Valid: true}
	}

	res, err := db.NewInsert().Model(content).Exec(ctx)
	if err != nil {
		fmt.Println("CreateAIContent error: ", err)
		return nil, err
	}

	content.Id, err = res.LastInsertId()
	if err != nil {
		fmt.Println("res.LastInsertId error: ", err)
		return nil, err
	}
	return content, nil
}
