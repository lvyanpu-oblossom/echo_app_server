package model

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/util"
	"net/http"
	"time"

	"github.com/uptrace/bun"
)

// UserAsset 用户资产模型
type UserAsset struct {
	bun.BaseModel `bun:"table:user_assets"`

	Id          int64     `bun:"id,pk,autoincrement"`
	UserId      string    `bun:"user_id"`
	AssetType   string    `bun:"asset_type"`
	TotalAmount int       `bun:"total_amount"`
	UsedAmount  int       `bun:"used_amount"`
	CreatedAt   time.Time `bun:"created_at"`
	UpdatedAt   time.Time `bun:"updated_at"`
}

// UserAssetTransaction 用户资产变更记录模型
type UserAssetTransaction struct {
	bun.BaseModel `bun:"table:user_asset_trans"`

	Id              int64                  `bun:"id,pk,autoincrement"`
	UserId          string                 `bun:"user_id"`
	AssetType       string                 `bun:"asset_type"`
	TransactionType string                 `bun:"transaction_type"` // income, expense, freeze, unfreeze
	Amount          int                    `bun:"amount"`
	BalanceBefore   int                    `bun:"balance_before"`
	BalanceAfter    int                    `bun:"balance_after"`
	SourceType      string                 `bun:"source_type"` // invite, purchase, consume, system
	SourceId        string                 `bun:"source_id"`
	RelatedId       string                 `bun:"related_id"`
	Description     string                 `bun:"description"`
	Detail          map[string]interface{} `bun:"detail"`
	CreatedAt       time.Time              `bun:"created_at"`
}

// GetUserAssets 获取用户资产
func GetUserAssets(db *bun.DB, ctx context.Context, userId string) ([]*UserAsset, error) {
	var assets []*UserAsset
	err := db.NewSelect().Model(&assets).
		Where("user_id = ?", userId).
		Scan(ctx)
	return assets, util.ParseDBQueryError(err)
}

// GetUserAssetByType 获取用户特定类型的资产
func GetUserAssetByType(db *bun.DB, ctx context.Context, userId string, assetType string) (*UserAsset, error) {
	asset := &UserAsset{}
	err := db.NewSelect().Model(asset).
		Where("user_id = ? AND asset_type = ?", userId, assetType).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return asset, nil
}

// CreateOrUpdateUserAsset 创建或更新用户资产
func CreateOrUpdateUserAsset(db *bun.DB, ctx context.Context, userId string, assetType string, amount int, sourceType string, sourceId string, description string) error {
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// 查找现有资产
		asset := &UserAsset{}
		err := tx.NewSelect().Model(asset).
			Where("user_id = ? AND asset_type = ?", userId, assetType).
			For("UPDATE").
			Scan(ctx)

		var balanceBefore int
		if err != nil {
			// 资产不存在，创建新记录
			asset = &UserAsset{
				UserId:      userId,
				AssetType:   assetType,
				TotalAmount: amount,
				UsedAmount:  0,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}
			balanceBefore = 0
			_, err = tx.NewInsert().Model(asset).Exec(ctx)
			if err != nil {
				return err
			}
		} else {
			// 更新现有记录
			balanceBefore = asset.TotalAmount
			asset.TotalAmount += amount
			asset.UpdatedAt = time.Now()
			_, err = tx.NewUpdate().Model(asset).
				Where("user_id = ? AND asset_type = ?", userId, assetType).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

		// 记录交易日志
		transaction := &UserAssetTransaction{
			UserId:          userId,
			AssetType:       assetType,
			TransactionType: "income",
			Amount:          amount,
			BalanceBefore:   balanceBefore,
			BalanceAfter:    balanceBefore + amount,
			SourceType:      sourceType,
			SourceId:        sourceId,
			Description:     description,
			CreatedAt:       time.Now(),
		}
		_, err = tx.NewInsert().Model(transaction).Exec(ctx)
		return err
	})
}

// ConsumeUserAsset 消费用户资产
func ConsumeUserAsset(db *bun.DB, ctx context.Context, userId string, assetType string, amount int, relatedId string, detail map[string]interface{}) error {
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// 查找现有资产
		asset := &UserAsset{}
		err := tx.NewSelect().Model(asset).
			Where("user_id = ? AND asset_type = ?", userId, assetType).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			return err
		}

		// 检查余额是否足够
		available := asset.TotalAmount - asset.UsedAmount
		if available < amount {
			return config.NewCodeError(http.StatusBadRequest, "insufficient_balance")
		}

		// 更新使用数量
		balanceBefore := asset.TotalAmount - asset.UsedAmount
		asset.UsedAmount += amount
		asset.UpdatedAt = time.Now()
		_, err = tx.NewUpdate().Model(asset).
			Where("user_id = ? AND asset_type = ?", userId, assetType).
			Exec(ctx)
		if err != nil {
			return err
		}

		// 记录交易日志
		transaction := &UserAssetTransaction{
			UserId:          userId,
			AssetType:       assetType,
			TransactionType: "expense",
			Amount:          amount,
			BalanceBefore:   balanceBefore,
			BalanceAfter:    balanceBefore - amount,
			SourceType:      "consume",
			RelatedId:       relatedId,
			Detail:          detail,
			CreatedAt:       time.Now(),
		}
		_, err = tx.NewInsert().Model(transaction).Exec(ctx)
		return err
	})
}
