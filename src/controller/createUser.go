package controller

import (
	"net/http"

	"github.com/rodrigoaustincascao/crud_go/src/configuration/logger"
	"github.com/rodrigoaustincascao/crud_go/src/configuration/validation"
	"github.com/rodrigoaustincascao/crud_go/src/controller/model/request"
	"github.com/rodrigoaustincascao/crud_go/src/model"
	"go.uber.org/zap/zapcore"

	"github.com/gin-gonic/gin"
)

var (
	UserDomainInterface model.UserDomainInterface
)

func CreateUser(c *gin.Context) {
	logger.Info("Init CreateUser controller",

		zapcore.Field{
			Key:    "journey",
			String: "createUser",
		},
	)
	var userRequest request.UserRequest

	if err := c.ShouldBindJSON(&userRequest); err != nil {
		logger.Error("Error trying to validade user info", err,
			zapcore.Field{
				Key:    "journey",
				String: "create user",
			},
		)
		errRest := validation.ValidateUserError(err)
		c.JSON(errRest.Code, errRest)
		return
	}

	domain := model.NewUserDomain(
		userRequest.Email,
		userRequest.Password,
		userRequest.Name,
		userRequest.Age)

	if err := domain.CreateUser(); err != nil {
		c.JSON(err.Code, err)
		return
	}

	logger.Info("User created successfully",
		zapcore.Field{
			Key:    "journey",
			String: "createUser",
		},
	)
	c.String(http.StatusOK, "")

}
