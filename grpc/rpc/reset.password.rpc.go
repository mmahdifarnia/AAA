package rpc

import (
	"context"

	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
)

func (s *AAAMicroServer) ForgetPassword(ctx context.Context, in *aaa_pb.ForgetPasswordInputPB) (*aaa_pb.ForgetPasswordOutputPB, error) {
	success, err := s.ResetPasswordService.ForgetPassword(ctx, &models.ForgetPasswordInput{
		Email: in.Email,
	})
	if err != nil {
		return nil, err
	}
	return &aaa_pb.ForgetPasswordOutputPB{Success: success}, nil
}

func (s *AAAMicroServer) ResetPassword(ctx context.Context, in *aaa_pb.ResetPasswordInputPB) (*aaa_pb.ResetPasswordOutputPB, error) {
	success, err := s.ResetPasswordService.ResetPassword(ctx, &models.ResetPasswordInput{
		Password: in.Password,
		Token:    in.Token,
	})
	if err != nil {
		return nil, err
	}
	return &aaa_pb.ResetPasswordOutputPB{Success: success}, nil
}
