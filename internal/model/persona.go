package model

import (
	"context"
	"database/sql"
	"echo_app_golang/internal/types"
	"echo_app_golang/util"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

// Persona 人设模型
type Persona struct {
	bun.BaseModel `bun:"table:personas"`

	Id        int64                  `bun:"id,pk,autoincrement"`
	OwnerId   string                 `bun:"owner_id"`
	OwnerType string                 `bun:"owner_type"`
	Name      string                 `bun:"name"`
	MaskId    string                 `bun:"mask_id"`
	Sex       string                 `bun:"sex"`
	Desc      string                 `bun:"description"`
	Img       string                 `bun:"img"`
	Extra     map[string]interface{} `bun:"extra"`
	CreatedAt time.Time              `bun:"created_at"`
	UpdatedAt time.Time              `bun:"updated_at"`
	IsDeleted bool                   `bun:"is_deleted"`
}

// UserPersonaSetting 用户人设设置
type UserPersonaSetting struct {
	bun.BaseModel `bun:"table:user_persona_settings"`

	UserId         string    `bun:"user_id,pk"`
	CurrentPersona int64     `bun:"current_persona"`
	CreatedAt      time.Time `bun:"created_at"`
	UpdatedAt      time.Time `bun:"updated_at"`
}

// CreatePersona 创建人设
func CreatePersona(db *bun.DB, ctx context.Context, persona *Persona) error {
	_, err := db.NewInsert().Model(persona).Exec(ctx)
	return util.ParseDBQueryError(err)
}

// GetPersonaByID 根据ID获取人设
func GetPersonaByID(db *bun.DB, ctx context.Context, id int64, ownerId string, ownerType string) (*Persona, error) {
	persona := &Persona{}
	err := db.NewSelect().Model(persona).
		Where("id = ? AND owner_id = ? AND owner_type = ? AND is_deleted = false", id, ownerId, ownerType).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return persona, nil
}

// GetPersonaByID 根据ID获取人设
func GetPersonaOnlyByID(db *bun.DB, ctx context.Context, id int64) (*Persona, error) {
	persona := &Persona{}
	err := db.NewSelect().Model(persona).
		Where("id = ? AND is_deleted = false", id).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return persona, nil
}

// UpdatePersona 更新人设
func UpdatePersona(db *bun.DB, ctx context.Context, id int64, updates map[string]interface{}) error {
	persona := &Persona{}

	query := db.NewUpdate().Model(persona).
		Where("id = ?", id).
		Set("updated_at = ?", time.Now())

	// 动态设置更新字段
	for field, value := range updates {
		query = query.Set(field+" = ?", value)
	}

	_, err := query.Exec(ctx)
	return util.ParseDBQueryError(err)
}

// GetPersonasByOwner 根据所有者获取人设列表
func GetPersonasByOwner(db *bun.DB, ctx context.Context, ownerId string, ownerType string) ([]*Persona, error) {
	var personas []*Persona
	err := db.NewSelect().Model(&personas).
		Where("owner_id = ? AND owner_type = ? AND is_deleted = false", ownerId, ownerType).
		Order("id DESC").
		Scan(ctx)
	return personas, util.ParseDBQueryError(err)
}

// GetPersonasByUserId 获取用户的人设列表（保持向后兼容）
func GetPersonasByUserId(db *bun.DB, ctx context.Context, userId string) ([]*Persona, error) {
	// 假设用户ID需要转换为int64，这里可能需要根据实际情况调整
	// 临时实现，可能需要修改
	var personas []*Persona
	err := db.NewSelect().Model(&personas).
		Where("owner_type = 'user' AND is_deleted = false and owner_id = ?", userId).
		Order("id DESC").
		Scan(ctx)
	return personas, util.ParseDBQueryError(err)
}

// SetCurrentPersona 设置当前人设
func SetCurrentPersona(db *bun.DB, ctx context.Context, userId string, personaId int64) error {
	// 检查人设是否存在（这里可能需要根据实际的用户ID类型调整）
	persona := &Persona{}
	err := db.NewSelect().Model(persona).
		Where("id = ? AND owner_type = 'user' AND is_deleted = false", personaId).
		Scan(ctx)
	if err != nil {
		return util.ParseDBQueryError(err)
	}

	// 插入或更新用户人设设置
	setting := &UserPersonaSetting{
		UserId:         userId,
		CurrentPersona: personaId,
		UpdatedAt:      time.Now(),
		CreatedAt:      time.Now(),
	}

	_, err = db.NewInsert().Model(setting).
		On("DUPLICATE KEY UPDATE").
		Set("current_persona = VALUES(current_persona)").
		Set("updated_at = VALUES(updated_at)").
		Exec(ctx)

	return util.ParseDBQueryError(err)
}

// GetCurrentPersona 获取当前人设ID
func GetCurrentPersonaId(db *bun.DB, ctx context.Context, userId string) (int64, error) {
	setting := &UserPersonaSetting{}
	err := db.NewSelect().Model(setting).
		Where("user_id = ?", userId).
		Scan(ctx)
	if err != nil {
		return 0, util.ParseDBQueryError(err)
	}
	return setting.CurrentPersona, nil
}

func GetPersona(db *bun.DB, ctx context.Context, persona_id int64) (*Persona, error) {
	persona := &Persona{}
	err := db.NewSelect().Model(persona).
		Where("id = ?", persona_id).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return persona, nil
}

// GetPersonasWithCurrent 获取用户人设列表并标记当前使用的人设
func GetPersonasWithCurrent(db *bun.DB, ctx context.Context, userId string) ([]types.PersonaInfo, int64, error) {
	personas, err := GetPersonasByUserId(db, ctx, userId)
	if err != nil {
		return nil, 0, err
	}

	currentPersonaId, _ := GetCurrentPersonaId(db, ctx, userId)

	var result []types.PersonaInfo
	for _, persona := range personas {
		result = append(result, types.PersonaInfo{
			Id:        persona.Id,
			Name:      persona.Name,
			Desc:      persona.Desc,
			Img:       persona.Img,
			Sex:       persona.Sex,
			CreatedAt: persona.CreatedAt.Unix(),
			UpdatedAt: persona.UpdatedAt.Unix(),
		})
	}

	return result, currentPersonaId, nil
}

// CreateWorkPersona 创建作品人设
func UpsertWorkPersona(db *bun.DB, ctx context.Context, persona *Persona) (*Persona, error) {

	fmt.Printf("【UpsertWorkPersona】Start persona= %v\n", persona)

	if persona.MaskId == "" {
		fmt.Printf("【UpsertWorkPersona】无MaskId persona.MaskId= %v\n", persona.MaskId)
		// 构建extra数据
		_, err := db.NewInsert().Model(persona).On("DUPLICATE KEY UPDATE").Exec(ctx)
		if err != nil {
			return nil, err
		}
		result := new(Persona)
		err = db.NewSelect().
			Model(result).
			Where("owner_id = ? and name = ? and owner_type = 'work'", persona.OwnerId, persona.Name).
			Scan(ctx)
		return result, err

	} else {

		fmt.Printf("【UpsertWorkPersona】有MaskId persona.MaskId= %v\n", persona.MaskId)

		existingPersona := new(Persona)
		err := db.NewSelect().
			Model(existingPersona).
			Where("mask_id = ?", persona.MaskId).
			Scan(ctx)

		if err == nil {

			fmt.Printf("【UpsertWorkPersona】MaskId数据存在 persona.MaskId= %v\n", persona.MaskId)

			// 找到了匹配MaskId的数据，进行更新
			persona.Id = existingPersona.Id
			persona.CreatedAt = existingPersona.CreatedAt
			persona.UpdatedAt = time.Now()

			fmt.Printf("【UpsertWorkPersona】按照MaskId更新数据 persona.MaskId= %v\n", persona.MaskId)

			_, err = db.NewUpdate().
				Model(persona).
				WherePK().
				Exec(ctx)

			if err != nil {
				fmt.Printf("【UpsertWorkPersona】按照MaskId更新数据出错 persona.MaskId= %v，err= %v\n", persona.MaskId, err)
				return nil, err
			}

			return persona, nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			// 查询出错，返回错误
			return nil, err
		}

		// 如果未找到匹配数据，按照owner_id和name作为联合主键查询
		existing2Persona := new(Persona)
		err = db.NewSelect().
			Model(existing2Persona).
			Where("owner_id = ? AND name = ? and owner_type = 'work'", persona.OwnerId, persona.Name).
			Scan(ctx)

		if err == nil {
			fmt.Printf("【UpsertWorkPersona】MaskId数据不存在，按照owner_id和name匹配到数据，按照owner_id和name更新数据 persona.MaskId= %v\n", persona.MaskId)
			// 找到了匹配数据，进行更新
			persona.Id = existing2Persona.Id
			persona.CreatedAt = existing2Persona.CreatedAt
			persona.UpdatedAt = time.Now()

			_, err = db.NewUpdate().
				Model(persona).
				WherePK().
				Exec(ctx)

			if err != nil {
				fmt.Printf("【UpsertWorkPersona】按照owner_id和name更新数据出错 persona.MaskId= %v，err= %v\n", persona.MaskId, err)
				return nil, err
			}

			return persona, nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			// 查询出错，返回错误
			return nil, err
		}

		fmt.Printf("【UpsertWorkPersona】MaskId数据不存在，按照owner_id和name匹配不到数据，进行插入 persona.MaskId= %v\n", persona.MaskId)

		// 没有找到匹配数据，进行插入
		persona.CreatedAt = time.Now()
		persona.UpdatedAt = time.Now()
		persona.IsDeleted = false

		_, err = db.NewInsert().
			Model(persona).
			Exec(ctx)

		if err != nil {
			return nil, err
		}

		// 查询插入后的完整数据
		result := new(Persona)
		err = db.NewSelect().
			Model(result).
			Where("id = ?", persona.Id).
			Scan(ctx)

		return result, err

	}
}

// CreateUserPersona 创建用户人设
func CreateUserPersona(db *bun.DB, ctx context.Context, userId string, name, desc, img, sex string, extra map[string]interface{}) (*Persona, error) {
	persona := &Persona{
		OwnerId:   userId,
		OwnerType: "user",
		Name:      name,
		Sex:       sex,
		Desc:      desc,
		Img:       img,
		Extra:     extra,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		IsDeleted: false,
	}

	err := CreatePersona(db, ctx, persona)
	return persona, err
}

// DeletePersona 软删除人设
func DeletePersona(db *bun.DB, ctx context.Context, id int64, ownerId string, ownerType string) error {
	_, err := db.NewUpdate().Model((*Persona)(nil)).
		Where("id = ? AND owner_id = ? AND owner_type = ?", id, ownerId, ownerType).
		Set("is_deleted = true").
		Set("updated_at = ?", time.Now()).
		Exec(ctx)
	return util.ParseDBQueryError(err)
}

// GetWorkPersonas 获取作品的人设列表
func GetWorkPersonas(db *bun.DB, ctx context.Context, workId string) ([]types.WorkPersonaInfo, error) {
	var personas []*Persona
	err := db.NewSelect().Model(&personas).
		Where("owner_id = ? AND owner_type = 'work' AND is_deleted = false", workId).
		Order("created_at DESC").
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	var result []types.WorkPersonaInfo
	for _, persona := range personas {
		// 从Extra字段中解析关系和答案信息
		relation := ""
		answers := ""
		if persona.Extra != nil {
			if relI, ok := persona.Extra["relation"]; ok {
				if rel, ok := relI.(string); ok {
					relation = rel
				}
			}
			if ansI, ok := persona.Extra["answers"]; ok {
				if ans, ok := ansI.(string); ok {
					answers = ans
				}
			}
		}

		result = append(result, types.WorkPersonaInfo{
			Name:      persona.Name,
			Desc:      persona.Desc,
			Img:       persona.Img,
			Sex:       persona.Sex,
			Relation:  relation,
			Answers:   answers,
			CreatedAt: persona.CreatedAt.Unix(),
			UpdatedAt: persona.UpdatedAt.Unix(),
		})
	}

	return result, nil
}

type UserPersonaRounds struct {
	bun.BaseModel `bun:"table:user_persona_rounds"`

	Id                  int64     `bun:"id,pk,autoincrement"`
	UserId              string    `bun:"user_id"`
	WorkId              int64     `bun:"work_id"`
	PersonaId           int64     `bun:"persona_id"`
	Rounds              int       `bun:"rounds"` // 智能体聊天轮次为0
	CreatedAt           time.Time `bun:"created_at"`
	UpdatedAt           time.Time `bun:"updated_at"`
	ReputationLevel     int       `bun:"reputation_level"`
	ReputationValue     int       `bun:"reputation_value"`
	CurrentBondRelation string    `bun:"current_bond_relation"`
}

func GetUserPersonaMaxRounds(db *bun.DB, ctx context.Context, userId string, workId int64) (int, error) {
	var rounds int
	rawQuery := "select max(rounds) from user_persona_rounds where user_id = ? and work_id = ?"
	err := db.NewRaw(rawQuery, userId, workId).Scan(ctx, &rounds)
	if err != nil {
		return -1, err
	}
	return rounds, nil
}

func GetUserWorkPersonas(db *bun.DB, ctx context.Context, userId string, workId int64) ([]*UserPersonaRounds, error) {
	var personas []*UserPersonaRounds
	err := db.NewSelect().Model(&personas).
		Where("user_id = ? AND work_id = ?", userId, workId).
		Order("created_at DESC").
		Scan(ctx)
	return personas, util.ParseDBQueryError(err)
}

func GetLastWorkPersonaRound(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64) (*UserPersonaRounds, error) {
	persona := new(UserPersonaRounds)
	err := db.NewSelect().Model(persona).
		Where("user_id = ? AND work_id = ? AND persona_id != ? AND persona_id > 0", userId, workId, personaId).
		Order("updated_at DESC").Limit(1).
		Scan(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return persona, util.ParseDBQueryError(err)
}

func InsertAgentPersonaRounds(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64, reputationLevel int) error {
	rounds := &UserPersonaRounds{
		UserId:          userId,
		WorkId:          workId,
		PersonaId:       personaId,
		Rounds:          0,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		ReputationLevel: reputationLevel,
	}

	_, err := db.NewInsert().Model(rounds).Exec(ctx)
	return err
}

func IncrUserPersonaRounds(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64) error {
	rounds := &UserPersonaRounds{
		UserId:    userId,
		WorkId:    workId,
		PersonaId: personaId,
		Rounds:    1,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err := db.NewInsert().Model(rounds).
		On("DUPLICATE KEY UPDATE").
		Set("rounds = rounds + 1").
		Set("updated_at = VALUES(updated_at)").
		Exec(ctx)

	return err
}

func GetUserWorkPersonaRound(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64) (*UserPersonaRounds, error) {
	persona := new(UserPersonaRounds)
	err := db.NewSelect().Model(persona).
		Where("user_id = ? AND work_id = ? AND persona_id = ?", userId, workId, personaId).
		Order("created_at DESC").
		Scan(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return persona, util.ParseDBQueryError(err)
}

// 设置用户人设好感度Level
func SetUserPersonaReputationLevel(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64, reputationLevel int) error {
	rounds := &UserPersonaRounds{
		UserId:          userId,
		WorkId:          workId,
		PersonaId:       personaId,
		ReputationLevel: reputationLevel,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	_, err := db.NewInsert().Model(rounds).
		On("DUPLICATE KEY UPDATE").
		Set("reputation_level = VALUES(reputation_level)").
		Set("updated_at = VALUES(updated_at)").
		Exec(ctx)

	return err
}

// 设置用户人设好感度Value
func SetUserPersonaReputationValue(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64, reputationValue int) error {
	rounds := &UserPersonaRounds{
		UserId:          userId,
		WorkId:          workId,
		PersonaId:       personaId,
		ReputationValue: reputationValue,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	_, err := db.NewInsert().Model(rounds).
		On("DUPLICATE KEY UPDATE").
		Set("reputation_value = VALUES(reputation_value)").
		Set("updated_at = VALUES(updated_at)").
		Exec(ctx)

	return err
}

// 设置用户人设当前关系
func SetUserPersonaCurrentBondRelation(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64, currentBondRelation string) error {
	rounds := &UserPersonaRounds{
		UserId:              userId,
		WorkId:              workId,
		PersonaId:           personaId,
		CurrentBondRelation: currentBondRelation,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	_, err := db.NewInsert().Model(rounds).
		On("DUPLICATE KEY UPDATE").
		Set("current_bond_relation = VALUES(current_bond_relation)").
		Set("updated_at = VALUES(updated_at)").
		Exec(ctx)

	return err
}

func SetUserPersonaRoundTime(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64) error {
	rounds := &UserPersonaRounds{
		UpdatedAt: time.Now(),
	}

	_, err := db.NewUpdate().Model(rounds).
		Set("updated_at = VALUES(updated_at)").
		Where("user_id = ? AND work_id = ? AND persona_id = ?", userId, workId, personaId).
		Exec(ctx)

	return err
}
