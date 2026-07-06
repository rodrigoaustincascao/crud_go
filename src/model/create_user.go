package model

import (
	"github.com/rodrigoaustincascao/crud_go/src/configuration/logger"
	"github.com/rodrigoaustincascao/crud_go/src/configuration/rest_err"
	"go.uber.org/zap/zapcore"
)

func (ud *UserDomain) CreateUser() *rest_err.RestErr {
	logger.Info("Init CreateUser model",
		zapcore.Field{
			Key:    "journey",
			String: "createUser",
		},
	)

	ud.EncryptPassword()
	return nil
}
