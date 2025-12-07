package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"shuyou-go/internal/config"
	"shuyou-go/internal/model"
	"shuyou-go/internal/repository"
)

// UserService 用户服务接口
type UserService interface {
	CreateUser(username, email, password string) (*model.User, error)
	Login(username, password string) (string, *model.User, error)
	GetUserByID(id uint) (*model.User, error)
	UpdateUser(user *model.User) error
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService 创建用户服务
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// CreateUser 创建用户
func (s *userService) CreateUser(username, email, password string) (*model.User, error) {
	// 检查用户名是否已存在
	if s.repo.ExistsByUsername(username) {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if email != "" && s.repo.ExistsByEmail(email) {
		return nil, errors.New("邮箱已被使用")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
		Status:   1,
	}

	return s.repo.Create(user)
}

// Login 用户登录
func (s *userService) Login(username, password string) (string, *model.User, error) {
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}

	// 检查用户状态
	if user.Status != 1 {
		return "", nil, errors.New("用户已被禁用")
	}

	// 生成 JWT token
	token, err := s.generateToken(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

// GetUserByID 根据ID获取用户
func (s *userService) GetUserByID(id uint) (*model.User, error) {
	return s.repo.FindByID(id)
}

// UpdateUser 更新用户
func (s *userService) UpdateUser(user *model.User) error {
	return s.repo.Update(user)
}

// generateToken 生成 JWT token
func (s *userService) generateToken(user *model.User) (string, error) {
	cfg := config.Get()
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Duration(cfg.JWT.ExpireTime) * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWT.Secret))
}
