package service

import (
	"api-waterway/global"
	"api-waterway/handler/request"
	"api-waterway/proto/user_proto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func UserCreate(c *gin.Context) {
	var json request.UserCreateForm

	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"massage": "验证失败",
		})
		return
	}

	create, err := global.UserProtoClient.UserCreate(c, &user_proto.UserCreateReq{
		Mobile:   json.Mobile,
		Password: json.Password,
		Name:     json.Name,
		Address:  json.Address,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"massage": "注册失败",
			"data":    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"massage": "注册成功",
		"data":    create,
	})

}
