-- ============================================
-- 1. works 表索引
-- ============================================
-- 用于高频的 is_deleted 和 status 组合查询
CREATE INDEX idx_works_deleted_status ON works (is_deleted, status);

-- 用于作品类型筛选
CREATE INDEX idx_works_type ON works (type);

-- 用于推荐状态筛选
CREATE INDEX idx_works_recommend_status ON works (recommend_status);

-- 用于查询子作品
CREATE INDEX idx_works_parent_work_id ON works (parent_work_id);

-- 用于复合查询：推荐作品列表（覆盖索引优化）
CREATE INDEX idx_works_recommend_query ON works (is_deleted, status, recommend_status, type, visitors);

-- 用于作品搜索时的时间排序分页
CREATE INDEX idx_works_status_deleted_created ON works (status, is_deleted, created_at);

-- ============================================
-- 2. works_favorites 表索引
-- ============================================
-- 用于检查用户是否收藏了某个作品
CREATE INDEX idx_favorites_user_work ON works_favorites (user_id, works_id);

-- 用于获取用户收藏列表并按时间分页
CREATE INDEX idx_favorites_user_time ON works_favorites (user_id, favorited_at);

-- ============================================
-- 3. conversations 表索引
-- ============================================
-- 用于获取用户会话列表（包含is_deleted过滤和时间排序）
CREATE INDEX idx_conversations_user_deleted_updated ON conversations (user_id, is_deleted, updated_at);

-- 用于根据 work_id 查找会话
CREATE INDEX idx_conversations_user_work_deleted ON conversations (user_id, work_id, is_deleted);

-- ============================================
-- 4. works_messages 表索引（核心高频表）
-- ============================================
-- 用于获取消息列表（最常用的组合查询）
CREATE INDEX idx_messages_user_work_persona_created ON works_messages (user_id, work_id, persona_id, created_at);

-- 用于按消息类型过滤
CREATE INDEX idx_messages_user_work_persona_type ON works_messages (user_id, work_id, persona_id, type, is_deleted);

-- 用于按角色过滤消息（获取用户消息）
CREATE INDEX idx_messages_user_work_persona_role ON works_messages (user_id, work_id, persona_id, role);

-- 用于统计用户消息数（按时间范围）
CREATE INDEX idx_messages_user_role_created ON works_messages (user_id, role, created_at);

-- 用于 followup 优先级查询（SelectCharacterByPriorityRank）
CREATE INDEX idx_messages_user_type_created ON works_messages (user_id, type, created_at);

-- 用于删除会话时查询所有消息
CREATE INDEX idx_messages_work_user_persona ON works_messages (work_id, user_id, persona_id);

-- ============================================
-- 5. conversations_rounds 表索引
-- ============================================
-- 用于获取用户与作品的对话轮次
CREATE INDEX idx_rounds_user_work ON conversations_rounds (user_id, work_id);

-- ============================================
-- 6. personas 表索引
-- ============================================
-- 优化按 owner 查询（组合 owner_type, is_deleted, owner_id）
CREATE INDEX idx_personas_owner_query ON personas (owner_type, is_deleted, owner_id, created_at);

-- ============================================
-- 7. user_persona_rounds 表索引
-- ============================================
-- 用于获取最近更新的 persona（按 updated_at 排序）
CREATE INDEX idx_user_persona_rounds_user_work_updated ON user_persona_rounds (user_id, work_id, updated_at);

-- 用于查询特定 persona 之外的记录
CREATE INDEX idx_user_persona_rounds_user_work_persona_updated ON user_persona_rounds (user_id, work_id, persona_id, updated_at);

-- ============================================
-- 8. story_reading_progress 表索引
-- ============================================
-- 用于获取用户的所有阅读进度（按更新时间排序）
CREATE INDEX idx_reading_progress_user_update ON story_reading_progress (user_id, update_at);

-- 用于获取作品的阅读统计（按更新时间排序）
CREATE INDEX idx_reading_progress_work_update ON story_reading_progress (works_id, update_at);

-- ============================================
-- 9. rag_message_relation 表索引
-- ============================================
-- 用于查询待处理和超时的 RAG 消息
CREATE INDEX idx_rag_status_started ON rag_message_relation (status, started_at);

-- 用于按状态和任务ID查询
CREATE INDEX idx_rag_task_status ON rag_message_relation (rag_task_id, status);

-- ============================================
-- 14. invite_applies 表索引
-- ============================================
-- SQL文件中已定义较完整，补充一个组合索引用于管理端列表查询
CREATE INDEX idx_invite_applies_status_time ON invite_applies (status, create_time);

-- ============================================
-- 17. works_messages_log 表索引
-- ============================================
-- 用于按消息ID查询日志
CREATE INDEX idx_messages_log_assistant_msg ON works_messages_log (assistant_msg_id);
CREATE INDEX idx_messages_log_user_msg ON works_messages_log (user_msg_id);
CREATE INDEX idx_messages_log_created ON works_messages_log (created_at);

-- ============================================
-- 18. ai_content 表索引
-- ============================================
-- 用于按 parent_input_id 查询
CREATE INDEX idx_ai_content_parent_input ON ai_content (parent_input_id);

-- 用于按状态和类型查询
CREATE INDEX idx_ai_content_status_type ON ai_content (status, type);

-- 用于按时间查询
CREATE INDEX idx_ai_content_created ON ai_content (create_at);

-- ============================================


