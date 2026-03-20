package user_dao

import (
	"context"
	"errors"

	"rustpbx-backend/data"
	"rustpbx-backend/internal/model"

	"gorm.io/gorm"
)

type UserDAO struct {
	db *gorm.DB
}

var ErrNotFound = errors.New("用户记录不存在")

func NewUserDAO() *UserDAO {

	return &UserDAO{
		db: data.GetDB(),
	}
}

// 创建用户
func (s *UserDAO) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	// log.Logger.Info("正在数据库中增添一个新的user数据", zap.Any("user", user))
	result := s.db.WithContext(ctx).Create(user)
	if result.Error != nil {
		//	log.Logger.Error("增添user数据失败", zap.Error(result.Error), log.Any("user", user))

		return nil, result.Error
	}
	//log.Logger.Info("增添user数据成功", zap.Any("user", user))

	return user, nil
}

// 根据 ID 获取用户
func (s *UserDAO) GetUserByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	// log.Logger.Info("正在数据库中通过ID查找user", zap.Int("ID", int(id)))
	err := s.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			//		log.Logger.Info("user通过ID查找不存在", zap.Error(err), zap.Int("ID", int(id)))

			return nil, ErrNotFound
		}
		//	log.Logger.Info("user通过ID查找失败", zap.Error(err), zap.Int("ID", int(id)))

		return nil, err
	}
	//log.Logger.Info("user通过ID查找成功", zap.Any("user", user))

	return &user, nil
}

// 根据 UUID 获取用户
func (s *UserDAO) GetUserByUUID(ctx context.Context, uuid string) (*model.User, error) {
	var user model.User
	err := s.db.WithContext(ctx).Where("uuid = ?", uuid).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			//		log.Logger.Info("user通过UUID查找不存在", zap.Error(err), zap.String("UUID", uuid))

			return nil, ErrNotFound
		}
		//	log.Logger.Info("user通过UUID查找失败", zap.Error(err), zap.String("UUID", uuid))

		return nil, err
	}
	////log.Logger.Info("user通过UUID查找成功", zap.Any("user", user))

	return &user, nil
}

// 更新用户信息
func (s *UserDAO) UpdateUser(ctx context.Context, user *model.User) error {
	//log.Logger.Info("正在数据库中更新user", zap.Any("user", user))

	if user.ID == 0 {
		return ErrNotFound
	}
	result := s.db.WithContext(ctx).Where("id = ?", user.ID).Updates(user)
	if result.Error != nil {
		return result.Error
	}

	return nil
}
func (s *UserDAO) UpdateUserByUUID(ctx context.Context, user *model.User) error {
	//log.Logger.Info("正在数据库中更新user", zap.Any("user", user))

	if user.UUID == "" {
		return ErrNotFound
	}
	result := s.db.WithContext(ctx).Where("uuid = ?", user.UUID).Updates(user)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// 根据 ID 删除用户
func (s *UserDAO) DeleteUserByID(ctx context.Context, id uint) error {
	//log.Logger.Info("正在数据库中通过ID删除user", zap.Int("ID", int(id)))

	result := s.db.WithContext(ctx).Delete(&model.User{}, id)
	if result.Error != nil {
		//	log.Logger.Info("删除user失败", zap.Error(result.Error), zap.Int("ID", int(id)))

		return result.Error
	}
	if result.RowsAffected == 0 {
		//	log.Logger.Info("未找到要删除的user", zap.Error(result.Error), zap.Int("ID", int(id)))

		return ErrNotFound
	}
	return nil
}

// 根据 UUID 删除用户
func (s *UserDAO) DeleteUserByUUID(ctx context.Context, uuid string) error {
	result := s.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&model.User{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// 分页
func Paginator(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page < 1 {
			page = 1
		}
		return db.Offset(pageSize * (page - 1)).Limit(pageSize)
	}
}

// 获取所有用户列表
func (s *UserDAO) GetAllUsers(ctx context.Context) ([]*model.User, error) {
	var users []*model.User
	page := 1
	pageSize := 10

	result := s.db.WithContext(ctx).
		Order("updated_at DESC").
		Scopes(Paginator(page, pageSize)).
		Find(&users)
	if result.Error != nil {
		//	log.Logger.Info("查询users失败", zap.Error(result.Error), zap.Int("page", page), zap.Int("pageSize", pageSize))

		return nil, result.Error
	}

	return users, nil
}

func (s *UserDAO) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := s.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound // 确保在记录不存在时返回 ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}
