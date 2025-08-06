package rpc

import (
	"context"

	"github.com/visakm/aaa/models"
	"github.com/visakm/grpc/protobuf/aaa_pb"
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
