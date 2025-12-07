package validator

import (
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

// Validate 验证结构体
func Validate(s interface{}) error {
	return validate.Struct(s)
}

// GetValidator 获取验证器实例
func GetValidator() *validator.Validate {
	return validate
}
