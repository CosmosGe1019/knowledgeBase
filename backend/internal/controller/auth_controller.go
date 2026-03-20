package controller

import (
	"errors"
	"net/http"
	"rustpbx-backend/internal/dao/user_dao"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/pkg/request"
	authservice "rustpbx-backend/internal/service/authService"
	"rustpbx-backend/internal/service/email_service"
	"rustpbx-backend/pkg/log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	UserDAO *user_dao.UserDAO
}

func NewAuthController() *AuthController {
	return &AuthController{
		UserDAO: user_dao.NewUserDAO(),
	}
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户通过邮箱和密码进行登录，会自动登出其他设备
// @Tags 用户认证
// @Accept  json
// @Produce json
// @Param   login body request.LoginRequest true "登录信息"
// @Success 200 {object} object "{"token": "string", "user": "object"} 登录成功，返回token和用户信息"
// @Failure 400 {string} string "参数错误"
// @Failure 401 {string} string "用户名或密码错误"
// @Failure 500 {string} string "生成token失败"
// @Router /api/auth/login [post]
func (ac *AuthController) Login(c *gin.Context) {
	// 解析并验证请求参数
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Logger.Error("Login: 参数解析失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 根据邮箱查找用户
	user, err := ac.UserDAO.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		log.Logger.Error("Login: 获取用户失败", zap.String("email", req.Email), zap.Error(err))
		c.JSON(http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		log.Logger.Error("Login: 密码验证失败", zap.String("email", req.Email), zap.Error(err))
		c.JSON(http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	// 生成有状态token，会自动登出其他设备
	token, err := authservice.GenerateStatefulToken(user.ID, user.Name, user.UUID)
	if err != nil {
		log.Logger.Error("Login: 生成token失败", zap.Uint("user_id", user.ID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, "生成token失败")
		return
	}

	// 设置Cookie
	if req.Remember {
		c.SetCookie("token", token, 86400*7, "/", "", false, true) // 7天
	} else {
		c.SetCookie("token", token, 86400, "/", "", false, true) // 1天
	}

	log.Logger.Info("Login: 登录成功", zap.String("email", req.Email), zap.Uint("user_id", user.ID))
	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user.ToModel(),
	})
}

// Register 用户注册
// @Summary 用户注册
// @Description 用户通过提供姓名、邮箱和密码进行注册
// @Tags 用户认证
// @Accept  json
// @Produce json
// @Param   register body request.RegisterRequest true "注册信息"
// @Success 200 {object} object "{"message": "string", "user": "object"} 注册成功，返回用户信息"
// @Failure 400 {string} string "参数错误或邮箱已被注册"
// @Failure 500 {string} string "创建用户失败"
// @Router /api/auth/register [post]
func (ac *AuthController) Register(c *gin.Context) {
	// 解析并验证请求参数
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Logger.Error("Register: 参数解析失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 检查邮箱是否已存在
	_, err := ac.UserDAO.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		if !errors.Is(err, user_dao.ErrNotFound) {
			log.Logger.Error("Register: 检查邮箱失败", zap.String("email", req.Email), zap.Error(err))
			c.JSON(http.StatusInternalServerError, "检查邮箱时发生错误")
			return
		}
		// 邮箱不存在，继续创建用户
	} else {
		log.Logger.Warn("Register: 邮箱已被注册", zap.String("email", req.Email))
		c.JSON(http.StatusBadRequest, "邮箱已被注册")
		return
	}

	codeManager := email_service.GetManager()
	// 验证验证码
	if !codeManager.VerifyCode(req.Email, req.Code) {
		log.Logger.Error("Register: 验证码验证失败", zap.String("email", req.Email))
		c.JSON(http.StatusBadRequest, "验证码错误")
		return
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Logger.Error("Register: 密码加密失败", zap.String("email", req.Email), zap.Error(err))
		c.JSON(http.StatusInternalServerError, "密码加密失败")
		return
	}

	// 创建用户
	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}
	_, err = ac.UserDAO.CreateUser(c.Request.Context(), user)
	if err != nil {
		log.Logger.Error("Register: 创建用户失败", zap.String("email", req.Email), zap.Error(err))
		c.JSON(http.StatusInternalServerError, "创建用户失败")
		return
	}

	log.Logger.Info("Register: 注册成功", zap.String("email", req.Email), zap.Uint("user_id", user.ID))
	c.JSON(http.StatusOK, gin.H{
		"message": "注册成功",
		"user":    user.ToModel(),
	})
}

// Logout 用户登出
// @Summary 用户登出
// @Description 清除用户的token cookie，完成登出
// @Tags 用户认证
// @Accept  json
// @Produce json
// @Success 200 {object} object "{"message": "string"} 登出成功"
// @Router /api/auth/logout [post]
func (ac *AuthController) Logout(c *gin.Context) {
	// 获取token
	token := getTokenFromRequest(c)
	if token != "" {
		// 撤销当前token
		authservice.RevokeToken(token)
	}

	c.SetCookie("token", "", -1, "/", "", false, true)
	log.Logger.Info("Logout: 登出成功", zap.String("uuid", c.GetString("uuid")))
	c.JSON(http.StatusOK, gin.H{"message": "登出成功"})
}

// Profile 获取用户信息
// @Summary 获取用户信息
// @Description 获取当前登录用户的信息
// @Tags 用户认证
// @Accept  json
// @Produce json
// @Success 200 {object} object "用户信息对象"
// @Failure 400 {string} string "无效的用户UUID"
// @Failure 404 {string} string "用户不存在"
// @Router /api/auth/profile [get]
func (ac *AuthController) Profile(c *gin.Context) {
	uuid := c.GetString("uuid")
	if uuid == "" {
		log.Logger.Warn("Profile: 无效的用户UUID")
		c.JSON(http.StatusBadRequest, "无效的用户UUID")
		return
	}

	user, err := ac.UserDAO.GetUserByUUID(c.Request.Context(), uuid)
	if err != nil {
		log.Logger.Error("Profile: 获取用户失败", zap.String("uuid", uuid), zap.Error(err))
		c.JSON(http.StatusNotFound, "用户不存在")
		return
	}

	log.Logger.Info("Profile: 获取用户信息成功", zap.String("uuid", uuid))
	c.JSON(http.StatusOK, user.ToModel())
}

// VerifyLogin 验证登录状态（检查token是否有效）
// @Summary 验证登录状态
// @Description 检查当前token是否有效（未过期且为真实token）
// @Tags 用户认证
// @Accept  json
// @Produce json
// @Success 200 {object} object "{"valid": "bool", "msg": "string"} token有效"
// @Failure 401 {string} string "token无效或已过期"
// @Router /api/auth/verify [get]
func (ac *AuthController) VerifyLogin(c *gin.Context) {
	uuid, exists := c.Get("uuid")
	if !exists {
		log.Logger.Warn("VerifyLogin: token无效或已过期")
		c.JSON(http.StatusUnauthorized, "token无效或已过期")
		return
	}

	log.Logger.Info("VerifyLogin: token有效", zap.String("uuid", uuid.(string)))
	c.JSON(http.StatusOK, gin.H{"valid": true, "msg": "token有效"})
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 用户修改自己的密码
// @Tags 用户认证
// @Accept  json
// @Produce json
// @Param   change_password body request.ChangePasswordRequest true "修改密码信息"
// @Success 200 {object} object "{"message": "string"} 密码修改成功"
// @Failure 400 {string} string "参数错误"
// @Failure 401 {string} string "原密码错误"
// @Failure 500 {string} string "修改密码失败"
// @Router /api/auth/change-password [put]
func (ac *AuthController) ChangePassword(c *gin.Context) {
	// 获取用户UUID
	uuid := c.GetString("uuid")
	if uuid == "" {
		log.Logger.Warn("ChangePassword: 无效的用户UUID")
		c.JSON(http.StatusBadRequest, "无效的用户UUID")
		return
	}

	// 解析并验证请求参数
	var req request.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Logger.Error("ChangePassword: 参数解析失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 获取用户信息
	user, err := ac.UserDAO.GetUserByUUID(c.Request.Context(), uuid)
	if err != nil {
		log.Logger.Error("ChangePassword: 获取用户失败", zap.String("uuid", uuid), zap.Error(err))
		c.JSON(http.StatusInternalServerError, "获取用户失败")
		return
	}

	// 验证原密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		log.Logger.Error("ChangePassword: 原密码验证失败", zap.String("uuid", uuid), zap.Error(err))
		c.JSON(http.StatusUnauthorized, "原密码错误")
		return
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Logger.Error("ChangePassword: 新密码加密失败", zap.String("uuid", uuid), zap.Error(err))
		c.JSON(http.StatusInternalServerError, "密码加密失败")
		return
	}

	// 更新用户密码
	user.Password = string(hashedPassword)
	err = ac.UserDAO.UpdateUser(c.Request.Context(), user)
	if err != nil {
		log.Logger.Error("ChangePassword: 更新密码失败", zap.String("uuid", uuid), zap.Error(err))
		c.JSON(http.StatusInternalServerError, "修改密码失败")
		return
	}

	// 撤销用户所有token，使其他设备登录失效
	authservice.RevokeUserTokens(uuid)

	log.Logger.Info("ChangePassword: 密码修改成功", zap.String("uuid", uuid))
	c.JSON(http.StatusOK, "密码修改成功")
}

// SendCode 发送邮箱验证码
// @Summary 发送邮箱验证码
// @Description 发送注册验证码到邮箱
// @Tags 用户认证
// @Accept  json
// @Produce json
// @Param   email path string true "邮箱地址"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "发送验证码失败"
// @Router /api/auth/send/{email} [get]
func (ac *AuthController) SendCode(c *gin.Context) {
	email := c.Param("email")
	codeManager := email_service.GetManager()
	err := codeManager.GenerateAndSendCode(email, 6, 1*time.Minute, 1*time.Minute)
	if err != nil {
		log.Logger.Error("SendCode: 发送验证码失败", zap.String("email", email), zap.Error(err))
		c.JSON(http.StatusInternalServerError, "发送验证码失败")
		return
	}

	log.Logger.Info("SendCode: 验证码发送成功", zap.String("email", email))
	c.JSON(http.StatusOK, "验证码发送成功")
}

// getTokenFromRequest 从请求中获取token
func getTokenFromRequest(c *gin.Context) string {
	// 1. 从Header获取
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	// 2. 从Cookie获取
	if cookie, err := c.Cookie("token"); err == nil {
		return cookie
	}

	// 3. 从URL参数获取
	return c.Query("token")
}
