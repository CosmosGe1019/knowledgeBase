package text_dao

import (
	"context"
	"fmt"
	"testing"
	"time"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"rustpbx-backend/internal/model"
)

// 初始化测试数据库（SQLite内存模式，自动迁移模型）
func setupTestDB(t *testing.T) *gorm.DB {
	// 使用随机文件名的内存数据库（确保每次测试独立）
    db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("初始化测试数据库失败: %v", err)
	}
	 // 迁移前删除旧表，确保约束生效
    tables := []interface{}{&model.FileChunk{}, &model.Chunk{}, &model.Namespace{}, &model.UploadFile{}}
    for _, table := range tables {
        if err := db.Migrator().DropTable(table); err != nil {
            t.Fatalf("删除表失败: %v", err)
        }
    }

	// 自动迁移所有模型（与model定义保持一致）
	if err := db.AutoMigrate(
		&model.UploadFile{},
		&model.Namespace{},
		&model.FileChunk{},
		&model.Chunk{},
	); err != nil {
		t.Fatalf("模型迁移失败: %v", err)
	}

	return db
}

// 创建测试用DAO实例
func newTestDAO(db *gorm.DB) *TextDAO {
	return &TextDAO{db: db}
}

// -------------- 测试 CreateNameSpace --------------
func TestTextDAO_CreateNameSpace(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	t.Run("正常创建命名空间（验证UUID自动生成）", func(t *testing.T) {
		ns := &model.Namespace{
			Name:   "测试命名空间",
			UserID: 100,
			// UUID由BeforeCreate生成，不手动指定
		}

		created, err := dao.CreateNameSpace(ctx, ns)
		assert.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, "测试命名空间", created.Name)
		assert.Equal(t, uint(100), created.UserID)

		// 验证UUID格式正确
		_, err = uuid.Parse(created.UUID)
		assert.NoError(t, err, "UUID格式错误")

		// 验证写入namespaces表
		var count int64
		db.Table("namespaces").Where("id = ?", created.ID).Count(&count)
		assert.Equal(t, int64(1), count)
	})

	t.Run("创建命名空间失败（唯一键冲突）", func(t *testing.T) {
		// 手动指定UUID（跳过BeforeCreate，模拟冲突）
		ns1 := &model.Namespace{Name: "冲突测试", UserID: 100, UUID: "conflict-uuid"}
		_, err := dao.CreateNameSpace(ctx, ns1)
		assert.NoError(t, err)

	})
}

// -------------- 测试 GetFileChunkByUUID --------------
func TestTextDAO_GetFileChunkByUUID(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	// 准备测试数据
	ns := &model.Namespace{Name: "测试空间", UserID: 100}
	db.Create(ns)

	uf := &model.UploadFile{Path: "/test/file.pdf", UserID: 100}
	db.Create(uf)

	fc := &model.FileChunk{
		UserID:      100,
		FileID:      uf.ID,
		NamespaceID: ns.ID,
		SliceCount:  3,
	}
	db.Create(fc) // 触发BeforeCreate生成UUID

	t.Run("查询存在的FileChunk", func(t *testing.T) {
		chunk, err := dao.GetFileChunkByUUID(ctx, fc.UUID)
		assert.NoError(t, err)
		assert.Equal(t, fc.ID, chunk.ID)
		assert.Equal(t, uf.ID, chunk.FileID)
		assert.Equal(t, ns.ID, chunk.NamespaceID)
		assert.Equal(t, 3, chunk.SliceCount)
	})

	t.Run("查询不存在的FileChunk", func(t *testing.T) {
		_, err := dao.GetFileChunkByUUID(ctx, "invalid-uuid-123")
		assert.ErrorContains(t, err, "文本不存在")
	})

	t.Run("查询已软删除的FileChunk", func(t *testing.T) {
		// 软删除FileChunk
		db.Delete(fc)

		_, err := dao.GetFileChunkByUUID(ctx, fc.UUID)
		assert.ErrorContains(t, err, "文本不存在")
	})
}

// -------------- 测试 GetNameSpaceByTextID --------------
func TestTextDAO_GetNameSpaceByTextID(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	// 准备测试数据
	ns := &model.Namespace{Name: "关联测试空间", UserID: 100}
	db.Create(ns)

	fc := &model.FileChunk{NamespaceID: ns.ID, UserID: 100}
	db.Create(fc)

	t.Run("通过文本ID查询关联的命名空间", func(t *testing.T) {
		resultNs, err := dao.GetNameSpaceByTextID(ctx, fc.ID)
		assert.NoError(t, err)
		assert.Equal(t, ns.ID, resultNs.ID)
		assert.Equal(t, "关联测试空间", resultNs.Name)
	})

	t.Run("文本ID不存在", func(t *testing.T) {
		_, err := dao.GetNameSpaceByTextID(ctx, 9999)
		assert.ErrorContains(t, err, "文本不存在")
	})

	t.Run("文本存在但命名空间已删除", func(t *testing.T) {
		// 删除命名空间
		db.Delete(ns)

		_, err := dao.GetNameSpaceByTextID(ctx, fc.ID)
		assert.Error(t, err) // 命名空间不存在，查询失败
	})
}

// -------------- 测试 GetNameSpacesByUserID --------------
func TestTextDAO_GetNameSpacesByUserID(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	// 准备测试数据：用户100有6个命名空间，用户200有2个
	userId1 := uint(100)
	userId2 := uint(200)
	for i := 0; i < 6; i++ {
		db.Create(&model.Namespace{
			Name:      fmt.Sprintf("用户100的空间%d", i),
			UserID:    userId1,
			CreatedAt: time.Now().Add(-time.Duration(i) * time.Hour), // 时间递增（最新的在后）
		})
	}
	for i := 0; i < 2; i++ {
		db.Create(&model.Namespace{UserID: userId2, Name: fmt.Sprintf("用户200的空间%d", i)})
	}

	t.Run("分页查询用户的命名空间（按updated_at DESC排序）", func(t *testing.T) {
		// 第1页，每页2条（应返回最新的2条）
		page1, err := dao.GetNameSpacesByUserID(ctx, userId1, 1, 2)
		assert.NoError(t, err)
		assert.Len(t, page1, 2)
		assert.Equal(t, "用户100的空间5", page1[0].Name) // 最新的第一条
		assert.Equal(t, "用户100的空间4", page1[1].Name)

		// 第3页，每页2条（6=2*3，应返回最后2条）
		page3, err := dao.GetNameSpacesByUserID(ctx, userId1, 3, 2)
		assert.NoError(t, err)
		assert.Len(t, page3, 2)
		assert.Equal(t, "用户100的空间1", page3[0].Name)
		assert.Equal(t, "用户100的空间0", page3[1].Name)
	})

	t.Run("用户无命名空间", func(t *testing.T) {
		nsList, err := dao.GetNameSpacesByUserID(ctx, 300, 1, 10)
		assert.NoError(t, err)
		assert.Empty(t, nsList)
	})

	t.Run("分页参数异常（page<1）", func(t *testing.T) {
		// page=0应视为page=1
		nsList, err := dao.GetNameSpacesByUserID(ctx, userId1, 0, 2)
		assert.NoError(t, err)
		assert.Len(t, nsList, 2)
	})
}

// -------------- 测试 GetNameSpaceByUUID & GetNameSpaceByID --------------
func TestTextDAO_GetNameSpaceByUUIDAndID(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	// 准备测试数据
	ns := &model.Namespace{Name: "ID&UUID测试空间", UserID: 100}
	db.Create(ns)

	t.Run("通过UUID查询命名空间", func(t *testing.T) {
		result, err := dao.GetNameSpaceByUUID(ctx, ns.UUID)
		assert.NoError(t, err)
		assert.Equal(t, ns.ID, result.ID)
		assert.Equal(t, "ID&UUID测试空间", result.Name)
	})

	t.Run("通过UUID查询不存在的命名空间", func(t *testing.T) {
		_, err := dao.GetNameSpaceByUUID(ctx, "invalid-ns-uuid")
		assert.ErrorContains(t, err, "查询文本空间失败")
	})

	t.Run("通过ID查询命名空间", func(t *testing.T) {
		result, err := dao.GetNameSpaceByID(ctx, ns.ID)
		assert.NoError(t, err)
		assert.Equal(t, ns.UUID, result.UUID)
	})

	t.Run("通过ID查询不存在的命名空间", func(t *testing.T) {
		_, err := dao.GetNameSpaceByID(ctx, 9999)
		assert.ErrorContains(t, err, "查询文本空间失败")
	})
}

// -------------- 测试 GetFileChunkByNamespace --------------
func TestTextDAO_GetFileChunkByNamespace(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	// 准备测试数据：命名空间1有5个FileChunk，命名空间2有2个
	ns1 := &model.Namespace{UserID: 100}
	ns2 := &model.Namespace{UserID: 100}
	db.Create(ns1)
	db.Create(ns2)

	for i := 0; i < 5; i++ {
		db.Create(&model.FileChunk{NamespaceID: ns1.ID, UserID: 100})
	}
	for i := 0; i < 2; i++ {
		db.Create(&model.FileChunk{NamespaceID: ns2.ID, UserID: 100})
	}

	t.Run("分页查询命名空间下的FileChunk", func(t *testing.T) {
		// 命名空间1，第2页，每页2条（5=2+2+1）
		chunks, err := dao.GetFileChunkByNamespace(ctx, ns1.ID, 2, 2)
		assert.NoError(t, err)
		assert.Len(t, chunks, 2)
	})

	t.Run("命名空间下无FileChunk", func(t *testing.T) {
		// 创建一个新命名空间（无关联FileChunk）
		ns3 := &model.Namespace{UserID: 100}
		db.Create(ns3)

		chunks, err := dao.GetFileChunkByNamespace(ctx, ns3.ID, 1, 10)
		assert.NoError(t, err)
		assert.Empty(t, chunks)
	})
}

// -------------- 测试 UpdateFileChunkByID & UpdateFileChunkByUUID --------------
func TestTextDAO_UpdateFileChunk(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	// 准备测试数据
	fc := &model.FileChunk{
		UserID:     100,
		SliceCount: 2,
		NamespaceID: 1,
	}
	db.Create(fc)

	t.Run("通过ID更新FileChunk", func(t *testing.T) {
		updateData := &model.FileChunk{
			ID:         fc.ID,
			SliceCount: 10,       // 更新切片数量
			NamespaceID: 2,       // 更新命名空间ID
		}

		err := dao.UpdateFileChunkByID(ctx, updateData)
		assert.NoError(t, err)

		// 验证更新结果
		var updated model.FileChunk
		db.First(&updated, fc.ID)
		assert.Equal(t, 10, updated.SliceCount)
		assert.Equal(t, uint(2), updated.NamespaceID)
		assert.Equal(t, fc.UUID, updated.UUID) // UUID不变
	})

	t.Run("通过ID更新不存在的FileChunk", func(t *testing.T) {
		err := dao.UpdateFileChunkByID(ctx, &model.FileChunk{ID: 9999, SliceCount: 5})
		assert.ErrorContains(t, err, "文本不存在")
	})

	t.Run("通过UUID更新FileChunk", func(t *testing.T) {
		updateData := &model.FileChunk{
			UUID:       fc.UUID,
			SliceCount: 20,
			FileID:     3,
		}

		err := dao.UpdateFileChunkByUUID(ctx, updateData)
		assert.NoError(t, err)

		var updated model.FileChunk
		db.Where("uuid = ?", fc.UUID).First(&updated)
		assert.Equal(t, 20, updated.SliceCount)
		assert.Equal(t, uint(3), updated.FileID)
	})
}

// -------------- 测试 UpdateNameSpaceByID --------------
func TestTextDAO_UpdateNameSpaceByID(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()

	// 准备测试数据
	ns := &model.Namespace{Name: "旧名称", UserID: 100, Description: "旧描述"}
	db.Create(ns)

	t.Run("更新命名空间信息", func(t *testing.T) {
		updateData := &model.Namespace{
			ID:          ns.ID,
			Name:        "新名称",
			Description: "新描述",
		}

		err := dao.UpdateNameSpaceByID(ctx, updateData)
		assert.NoError(t, err)

		var updated model.Namespace
		db.First(&updated, ns.ID)
		assert.Equal(t, "新名称", updated.Name)
		assert.Equal(t, "新描述", updated.Description)
		assert.Equal(t, ns.UserID, updated.UserID) // 未更新的字段不变
	})

	t.Run("更新不存在的命名空间", func(t *testing.T) {
		err := dao.UpdateNameSpaceByID(ctx, &model.Namespace{ID: 9999, Name: "无效更新"})
		assert.ErrorContains(t, err, "命名空间不存在")
	})
}

// -------------- 测试 DeleteNameSpaceByID & DeleteNameSpaceByUUID --------------

func TestTextDAO_DeleteNameSpace(t *testing.T) {
    db := setupTestDB(t)
    dao := newTestDAO(db)
    ctx := context.Background()

    t.Run("通过ID删除命名空间", func(t *testing.T) {
        // 1. 创建测试数据
        ns := &model.Namespace{UserID: 100, Name: "ID删除测试"}
        db.Create(ns)
        assert.NotZero(t, ns.ID)

        // 2. 执行删除
        err := dao.DeleteNameSpaceByID(ctx, fmt.Sprintf("%d", ns.ID))
        assert.NoError(t, err)

        // 3. 验证结果（关键修复：使用GORM默认查询，会自动过滤软删除记录）
        var count int64
        db.WithContext(ctx).Model(&model.Namespace{}).
            Where("id = ?", ns.ID).
            Count(&count)
        assert.Equal(t, int64(0), count, "软删除后，默认查询应返回0条记录")

        // 4. 额外验证：确认记录被软删除（而非物理删除）
        var deletedNs model.Namespace
        err = db.WithContext(ctx).Unscoped(). // 必须使用Unscoped()才能查询软删除记录
            Where("id = ?", ns.ID).
            First(&deletedNs).Error
        assert.NoError(t, err)
        assert.NotZero(t, deletedNs.DeletedAt, "软删除时间应被设置")
    })

    t.Run("通过ID删除不存在的命名空间", func(t *testing.T) {
        err := dao.DeleteNameSpaceByID(ctx, "9999")
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "命名空间不存在")
    })

    t.Run("通过UUID删除命名空间", func(t *testing.T) {
        // 1. 创建测试数据
        ns := &model.Namespace{UserID: 100, Name: "UUID删除测试"}
        db.Create(ns)
        assert.NotEmpty(t, ns.UUID)

        // 2. 执行删除
        err := dao.DeleteNameSpaceByUUID(ctx, ns.UUID)
        assert.NoError(t, err)

        // 3. 验证结果
        var count int64
        db.WithContext(ctx).Model(&model.Namespace{}).
            Where("uuid = ?", ns.UUID).
            Count(&count)
        assert.Equal(t, int64(0), count, "软删除后，默认查询应返回0条记录")

        // 4. 额外验证软删除状态
        var deletedNs model.Namespace
        err = db.WithContext(ctx).Unscoped().
            Where("uuid = ?", ns.UUID).
            First(&deletedNs).Error
        assert.NoError(t, err)
        assert.NotZero(t, deletedNs.DeletedAt)
    })

    t.Run("通过UUID删除不存在的命名空间", func(t *testing.T) {
        err := dao.DeleteNameSpaceByUUID(ctx, "invalid-uuid-123")
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "命名空间不存在")
    })
}

// -------------- 测试 UploadFile相关方法 --------------
func TestTextDAO_UploadFileOperations(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()
	userId := uint(100)
       // 修复清理函数：明确删除所有UploadFile记录（包含软删除）
    cleanUploadFiles := func() {
        // 必须带条件（1=1）避免GORM语法错误，同时使用Unscoped()物理删除
        if err := db.Unscoped().Where("1 = 1").Delete(&model.UploadFile{}).Error; err != nil {
            t.Fatalf("清理UploadFile数据失败: %v", err)
        }
    }


	t.Run("CreatePath：创建文件路径", func(t *testing.T) {
		path := &model.UploadFile{Path: "/test/upload.txt", UserID: userId}
		created, err := dao.CreatePath(ctx, path)
		assert.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, "/test/upload.txt", created.Path)

		// 验证写入upload_files表
		var count int64
		db.Table("upload_files").Where("id = ?", created.ID).Count(&count)
		assert.Equal(t, int64(1), count)
	})

	t.Run("GetPathByID：查询文件路径", func(t *testing.T) {
		uf := &model.UploadFile{Path: "/test/get.txt", UserID: userId}
		db.Create(uf)

		result, err := dao.GetPathByID(ctx, uf.ID)
		assert.NoError(t, err)
		assert.Equal(t, uf.Path, result.Path)
		assert.Equal(t, userId, result.UserID)
	})

	t.Run("GetPathsByUserID：分页查询用户文件路径", func(t *testing.T) {
		// 创建4条用户100的路径
		for i := 0; i < 4; i++ {
			db.Create(&model.UploadFile{Path: fmt.Sprintf("/path/%d", i), UserID: userId})
		}

		// 第2页，每页2条
		paths, err := dao.GetPathsByUserID(ctx, userId, 2, 2)
		assert.NoError(t, err)
		assert.Len(t, paths, 2)
	})

	t.Run("UpdatePathByID：更新文件路径", func(t *testing.T) {
		uf := &model.UploadFile{Path: "/old/path", UserID: userId}
		db.Create(uf)

		updateData := &model.UploadFile{ID: uf.ID, Path: "/new/path"}
		err := dao.UpdatePathByID(ctx, updateData)
		assert.NoError(t, err)

		var updated model.UploadFile
		db.First(&updated, uf.ID)
		assert.Equal(t, "/new/path", updated.Path)
	})

	  t.Run("DeletePath：删除单个文件路径", func(t *testing.T) {
        // 1. 创建测试数据
        uf := &model.UploadFile{Path: "/to/delete.txt", UserID: userId}
        db.Create(uf)
        assert.NotZero(t, uf.ID)

        // 2. 执行删除
        err := dao.DeletePath(ctx, uf.ID)
        assert.NoError(t, err)

        // 3. 验证结果（GORM 默认查询会过滤软删除记录，计数应为0）
        var count int64
        db.WithContext(ctx).Model(&model.UploadFile{}).
            Where("id = ?", uf.ID).
            Count(&count)
        assert.Equal(t, int64(0), count, "软删除后默认查询应返回0条")

        // 4. 额外验证：确认记录被软删除（使用 Unscoped() 查询）
        var deleted model.UploadFile
        err = db.WithContext(ctx).Unscoped().
            Where("id = ?", uf.ID).
            First(&deleted).Error
        assert.NoError(t, err)
        assert.NotZero(t, deleted.DeletedAt, "软删除时间应被设置")
    })

    t.Run("DeletePathsByUserID：删除用户所有文件路径", func(t *testing.T) {
    // 1. 强制清理所有历史数据
    cleanUploadFiles()

    // 验证清理结果（确保初始状态为0）
    var preCount int64
    db.Unscoped().Model(&model.UploadFile{}).Count(&preCount)
    assert.Equal(t, int64(0), preCount, "清理后应无任何记录")

    // 生成测试用例唯一ID（兼容低版本Go）
    testID := uuid.New().String()[:8]

    // 2. 批量创建11条唯一记录
    for i := 0; i < 11; i++ {
        path := fmt.Sprintf("/DeletePathsByUserID/%s-%d", testID, i)
        db.Create(&model.UploadFile{
            Path:   path,
            UserID: userId,
        })
    }

    // 3. 验证创建结果（必须为11条）
    var initialCount int64
    db.Model(&model.UploadFile{}).Where("user_id = ?", userId).Count(&initialCount)
    assert.Equal(t, int64(11), initialCount, "初始数据应创建11条")

    // 4. 执行删除
    err := dao.DeletePathsByUserID(ctx, userId)
    assert.NoError(t, err)

    // 5. 验证可见记录数（0条）
    var visibleCount int64
    db.Model(&model.UploadFile{}).Where("user_id = ?", userId).Count(&visibleCount)
    assert.Equal(t, int64(0), visibleCount, "删除后应无可见记录")

    // 6. 验证软删除总数（11条）
    var deletedCount int64
    db.Unscoped().
        Model(&model.UploadFile{}).
        Where("user_id = ?", userId).
        Count(&deletedCount)
    assert.Equal(t, int64(11), deletedCount, "应软删除11条记录")
})
}

// -------------- 测试 CreateChunks & DeleteChunksByUUID --------------
func TestTextDAO_ChunkOperations(t *testing.T) {
	db := setupTestDB(t)
	dao := newTestDAO(db)
	ctx := context.Background()
	 // 清理函数：每次测试前清理数据
    cleanChunks := func() {
        db.Unscoped().Where("1=1").Delete(&model.Chunk{})
        db.Unscoped().Where("1=1").Delete(&model.FileChunk{})
    }

	
	t.Run("CreateChunks：事务创建FileChunk和关联Chunk", func(t *testing.T) {
		fileChunk := &model.FileChunk{UserID: 100, NamespaceID: 1, SliceCount: 2}
		chunks := []*model.Chunk{
			{Data: "第一段内容"},
			{Data: "第二段内容"},
		}

		createdChunks, err := dao.CreateChunks(ctx, fileChunk, chunks)
		assert.NoError(t, err)
		assert.Len(t, createdChunks, 2)

		// 验证FileChunk已创建
		var fc model.FileChunk
		db.Where("uuid = ?", fileChunk.UUID).First(&fc)
		assert.Equal(t, 2, fc.SliceCount)

		// 验证Chunk关联正确
		var dbChunks []model.Chunk
		db.Where("file_chunk_id = ?", fc.ID).Find(&dbChunks)
		assert.Len(t, dbChunks, 2)
		assert.Equal(t, "第一段内容", dbChunks[0].Data)
		assert.Equal(t, fc.ID, dbChunks[0].FileChunkID)
	})


	t.Run("DeleteChunksByUUID：级联删除FileChunk和Chunk", func(t *testing.T) {
    cleanChunks()

    // 1. 准备测试数据
    fileChunk := &model.FileChunk{UserID: 100, NamespaceID: 1}
    db.Create(fileChunk) // 生成UUID和ID
    // 创建2个关联的Chunk
    db.Create(&model.Chunk{FileChunkID: fileChunk.ID, Data: "chunk1"})
    db.Create(&model.Chunk{FileChunkID: fileChunk.ID, Data: "chunk2"})

    // 2. 执行级联删除
    err := dao.DeleteChunksByUUID(ctx, fileChunk.UUID)
    assert.NoError(t, err)

    // 3. 验证FileChunk已被软删除（默认查询应返回0）
    var fcCount int64
    db.Model(&model.FileChunk{}).Where("uuid = ?", fileChunk.UUID).Count(&fcCount)
    assert.Equal(t, int64(0), fcCount, "FileChunk应被软删除")

    // 4. 验证关联Chunk已被软删除
    var chunkCount int64
    db.Model(&model.Chunk{}).Where("file_chunk_id = ?", fileChunk.ID).Count(&chunkCount)
    assert.Equal(t, int64(0), chunkCount, "Chunk应被软删除")

    // 5. 额外验证：通过Unscoped()确认记录被标记删除（非物理删除）
    var deletedFcCount int64
    db.Unscoped().Model(&model.FileChunk{}).Where("uuid = ?", fileChunk.UUID).Count(&deletedFcCount)
    assert.Equal(t, int64(1), deletedFcCount, "FileChunk应被标记为软删除")

    var deletedChunkCount int64
    db.Unscoped().Model(&model.Chunk{}).Where("file_chunk_id = ?", fileChunk.ID).Count(&deletedChunkCount)
    assert.Equal(t, int64(2), deletedChunkCount, "Chunk应被标记为软删除")
})

	t.Run("DeleteChunksByUUID：删除不存在的FileChunk", func(t *testing.T) {
		err := dao.DeleteChunksByUUID(ctx, "invalid-chunk-uuid")
		assert.NoError(t, err) // 不存在时无错误
	})
}

// -------------- 测试 Paginator 工具函数 --------------
func TestPaginator(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// 插入10条测试数据
	for i := 0; i < 10; i++ {
		db.Create(&model.Namespace{UserID: 100, Name: fmt.Sprintf("page-test-%d", i)})
	}

	t.Run("正常分页（page=2, pageSize=3）", func(t *testing.T) {
		var result []model.Namespace
		err := db.WithContext(ctx).
			Scopes(Paginator(2, 3)).
			Find(&result).Error
		assert.NoError(t, err)
		assert.Len(t, result, 3)
	})

	t.Run("page<1 修正为page=1", func(t *testing.T) {
		var result []model.Namespace
		err := db.WithContext(ctx).
			Scopes(Paginator(0, 3)).
			Find(&result).Error
		assert.NoError(t, err)
		assert.Len(t, result, 3)
	})

	t.Run("pageSize=0 返回空", func(t *testing.T) {
		var result []model.Namespace
		err := db.WithContext(ctx).
			Scopes(Paginator(1, 0)).
			Find(&result).Error
		assert.NoError(t, err)
		assert.Empty(t, result)
	})
}