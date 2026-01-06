package service

import (
	"context"
	"fmt"
	"srv-user/handler/model"
	"srv-user/pkg/md5"
	"srv-user/proto/user_proto"
)

type Server struct {
	user_proto.UnimplementedUserProtoServer
}

func (s *Server) UserCreate(_ context.Context, in *user_proto.UserCreateReq) (*user_proto.UserCreateResp, error) {
	var user model.User

	err := user.UserLogin(in.Mobile)
	if err != nil {
		return nil, err
	}

	if user.Id > 0 {
		return nil, fmt.Errorf("禁止重复注册")
	}

	user = model.User{
		Mobile:   in.Mobile,
		Password: md5.Md5(in.Password),
		Name:     in.Name,
		Address:  in.Address,
	}
	err = user.UserCreate()
	if err != nil {
		return nil, err
	}

	return &user_proto.UserCreateResp{UserId: int32(user.Id)}, nil
}
