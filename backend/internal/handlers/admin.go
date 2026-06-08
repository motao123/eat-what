package handlers

import (
	"crypto/subtle"
	"ninimenu/internal/config"
	"ninimenu/internal/middleware"
	"ninimenu/internal/utils"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Password string `json:"password" binding:"required"`
}

func AppLogin(c *gin.Context) {
	if middleware.RejectIfAuthRateLimited(c, "app-login") {
		return
	}

	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "密码不能为空")
		return
	}

	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(config.C.AppPassword)) != 1 {
		middleware.RecordAuthFailure(c, "app-login")
		utils.Unauthorized(c, "应用密码错误")
		return
	}

	middleware.ResetAuthFailures(c, "app-login")
	token, err := middleware.GenerateAppToken()
	if err != nil {
		utils.InternalError(c, "生成应用Token失败")
		return
	}
	utils.Success(c, gin.H{"verified": true, "token": token})
}

func Login(c *gin.Context) {
	if middleware.RejectIfAuthRateLimited(c, "admin-login") {
		return
	}

	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "密码不能为空")
		return
	}

	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(config.C.AdminPassword)) != 1 {
		middleware.RecordAuthFailure(c, "admin-login")
		utils.Unauthorized(c, "密码错误")
		return
	}

	middleware.ResetAuthFailures(c, "admin-login")
	token, err := middleware.GenerateToken()
	if err != nil {
		utils.InternalError(c, "生成Token失败")
		return
	}

	utils.Success(c, gin.H{"token": token})
}
