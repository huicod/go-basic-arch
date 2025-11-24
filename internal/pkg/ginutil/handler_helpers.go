package ginutil

import (
	"fmt"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/coder"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// translateValidatorError 将 validator 的详细错误翻译成用户可读的中文消息
// 这是一个内部辅助函数，所以是小写开头
func translateValidatorError(err error) string {
	// 检查 err 是否是 validator.ValidationErrors 类型
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		var errMsgs []string

		for _, fe := range validationErrors {
			// fe.Field() 是在 router.go 中注册的 json 标签名
			// fe.Tag() 是验证规则 (e.g., "required", "min")
			// fe.Param() 是规则的参数 (e.g., "6")

			var msg string
			switch fe.Tag() {
			case "required":
				msg = fmt.Sprintf("字段 [%s] 是必填项", fe.Field())
			case "min":
				msg = fmt.Sprintf("字段 [%s] 的长度不能少于 %s", fe.Field(), fe.Param())
			case "max":
				msg = fmt.Sprintf("字段 [%s] 的长度不能超过 %s", fe.Field(), fe.Param())
			case "email":
				msg = fmt.Sprintf("字段 [%s] 必须是有效的Email格式", fe.Field())
			case "url":
				msg = fmt.Sprintf("字段 [%s] 必须是有效的URL格式", fe.Field())
			default:
				msg = fmt.Sprintf("字段 [%s] 未满足 [%s] 规则", fe.Field(), fe.Tag())
			}
			errMsgs = append(errMsgs, msg)
		}

		// 将所有字段的错误信息用分号拼接
		return strings.Join(errMsgs, "; ")
	}

	// 如果不是 validator 错误（比如 JSON 格式本身就错了），则返回原始错误信息
	return err.Error()
}

// BindAndValidate 封装了请求绑定、验证和标准错误返回的逻辑。
// 这是一个导出的辅助函数，所以是大写开头。
// 如果发生错误，它会向 Gin 写入 JSON 响应并返回 true (表示有错误)。
func BindAndValidate(c *gin.Context, req any) bool {
	// 尝试绑定和验证
	if err := c.ShouldBindJSON(req); err != nil {

		// 调用翻译函数来获取具体的错误信息
		humanReadableError := translateValidatorError(err)

		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			// 使用更准确的 "参数无效" 错误码
			Code: coder.INVALID_PARAMETER,
			// 在 Msg 中返回具体的字段错误
			Msg: humanReadableError,
		})
		return true // true = 发生了错误
	}
	return false // false = 成功，没有错误
}
