package handler

import (
	"ddd-go/api/http/dto"
	"ddd-go/common/utils"
	"ddd-go/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
	jwtSecret   string
}

func NewUserHandler(userService *service.UserService, jwtSecret string) *UserHandler {
	return &UserHandler{
		userService: userService,
		jwtSecret:   jwtSecret,
	}
}

// Register 用户注册
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "参数错误",
			Details: err.Error(),
		})
		return
	}

	user, err := h.userService.Register(c.Request.Context(),
		req.Username, req.Email, req.Password, req.Phone)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "注册失败",
			Details: err.Error(),
		})
		return
	}

	// 生成JWT Token
	token, err := utils.GenerateJWT(user.ID, user.Username, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    500,
			Message: "生成Token失败",
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "注册成功",
		Data: dto.LoginResponse{
			Token: token,
			User:  dto.FromBO(user),
		},
	})
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "参数错误",
			Details: err.Error(),
		})
		return
	}

	user, err := h.userService.Login(c.Request.Context(),
		req.Identifier, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Code:    401,
			Message: "登录失败",
			Details: err.Error(),
		})
		return
	}

	// 生成JWT Token
	token, err := utils.GenerateJWT(user.ID, user.Username, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    500,
			Message: "生成Token失败",
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "登录成功",
		Data: dto.LoginResponse{
			Token: token,
			User:  dto.FromBO(user),
		},
	})
}

// GetProfile 获取用户信息
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetInt64("user_id")

	user, err := h.userService.GetUserInfo(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    404,
			Message: "用户不存在",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "获取成功",
		Data:    dto.FromBO(user),
	})
}

// ChangePassword 修改密码
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "参数错误",
			Details: err.Error(),
		})
		return
	}

	err := h.userService.ChangePassword(c.Request.Context(),
		userID, req.OldPassword, req.NewPassword)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "修改密码失败",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "密码修改成功",
	})
}

// UpdateProfile 更新用户信息
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "参数错误",
			Details: err.Error(),
		})
		return
	}

	user, err := h.userService.UpdateUserInfo(c.Request.Context(),
		userID, req.Email, req.Phone)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "更新用户信息失败",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "更新成功",
		Data:    dto.FromBO(user),
	})
}

// GetUserList 获取用户列表
func (h *UserHandler) GetUserList(c *gin.Context) {
	var req dto.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "参数错误",
			Details: err.Error(),
		})
		return
	}

	// 设置默认值
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Size == 0 {
		req.Size = 10
	}

	users, total, err := h.userService.GetUserList(c.Request.Context(),
		req.Page, req.Size, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    500,
			Message: "获取用户列表失败",
			Details: err.Error(),
		})
		return
	}

	// 转换为响应DTO
	userResponses := make([]dto.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = dto.FromBO(user)
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "获取成功",
		Data: dto.UserListResponse{
			Total: total,
			Page:  req.Page,
			Size:  req.Size,
			Users: userResponses,
		},
	})
}

// DisableUser 禁用用户（管理员）
func (h *UserHandler) DisableUser(c *gin.Context) {
	userID := c.Param("id")
	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "用户ID格式错误",
		})
		return
	}

	err = h.userService.DisableUser(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "禁用用户失败",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "禁用成功",
	})
}

// EnableUser 启用用户（管理员）
func (h *UserHandler) EnableUser(c *gin.Context) {
	userID := c.Param("id")
	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "用户ID格式错误",
		})
		return
	}

	err = h.userService.EnableUser(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    400,
			Message: "启用用户失败",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "启用成功",
	})
}

// AuthMiddleware JWT认证中间件
func (h *UserHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    401,
				Message: "未提供认证Token",
			})
			c.Abort()
			return
		}

		// 去掉Bearer前缀
		if len(token) > 7 && strings.ToUpper(token[0:7]) == "BEARER " {
			token = token[7:]
		}

		claims, err := utils.ParseJWT(token, h.jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    401,
				Message: "Token无效或已过期",
			})
			c.Abort()
			return
		}

		// 将用户ID设置到上下文中
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		c.Next()
	}
}

// AdminMiddleware 管理员权限中间件
func (h *UserHandler) AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 这里可以检查用户是否为管理员
		// 简单示例，实际项目中需要从数据库或缓存中获取用户角色
		userID := c.GetInt64("user_id")

		// 假设用户ID为1的是管理员（仅示例）
		if userID != 1 {
			c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    403,
				Message: "权限不足，需要管理员权限",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

