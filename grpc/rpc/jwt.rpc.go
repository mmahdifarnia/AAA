package rpc

import (
	"context"

	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
)

func (s *AAAMicroServer) SignIn(ctx context.Context, in *aaa_pb.SignInInputPB) (*aaa_pb.SignInOutputPB, error) {
	signInOutput, err := s.JwtService.SignIn(ctx, &models.SignInInput{
		Email:    in.Email,
		Password: in.Password,
	})
	if err != nil {
		return nil, err
	}

	var addressPB *aaa_pb.AddressPB
	if signInOutput.User.Address != nil {
		addressPB = &aaa_pb.AddressPB{
			Country:    signInOutput.User.Address.Country,
			City:       signInOutput.User.Address.City,
			Street:     signInOutput.User.Address.Street,
			PostalCode: signInOutput.User.Address.PostalCode,
		}
	}

	return &aaa_pb.SignInOutputPB{
		User: &aaa_pb.UserPB{
			Id:        signInOutput.User.ID.Hex(),
			Username:  signInOutput.User.Username,
			FirstName: signInOutput.User.FirstName,
			LastName:  signInOutput.User.LastName,
			Email:     signInOutput.User.Email,
			Address:   addressPB,
		},
		Token: &aaa_pb.JwtTokenPB{
			AccessToken:  signInOutput.Token.AccessToken,
			RefreshToken: signInOutput.Token.RefreshToken,
		},
	}, nil
}

func (s *AAAMicroServer) SignUp(ctx context.Context, in *aaa_pb.SignUpInputPB) (*aaa_pb.SignUpOutputPB, error) {
	signUpOutput, err := s.JwtService.SignUp(ctx, &models.SignUpInput{
		FirstName: in.FirstName,
		LastName:  in.LastName,
		Email:     in.Email,
		Password:  in.Password,
	})
	if err != nil {
		return nil, err
	}

	return &aaa_pb.SignUpOutputPB{
		User: &aaa_pb.UserPB{
			Id:        signUpOutput.User.ID.Hex(),
			Username:  signUpOutput.User.Username,
			FirstName: signUpOutput.User.FirstName,
			LastName:  signUpOutput.User.LastName,
			Email:     signUpOutput.User.Email,
		},
		Token: &aaa_pb.JwtTokenPB{
			AccessToken:  signUpOutput.Token.AccessToken,
			RefreshToken: signUpOutput.Token.RefreshToken,
		},
	}, nil
}

func (s *AAAMicroServer) RefreshToken(ctx context.Context, in *aaa_pb.RefreshTokenInputPB) (*aaa_pb.JwtTokenPB, error) {
	refreshTokenOutput, err := s.JwtService.RefreshToken(ctx, &models.RefreshTokenInput{
		RefreshToken: in.RefreshToken,
	})
	if err != nil {
		return nil, err
	}

	return &aaa_pb.JwtTokenPB{
		AccessToken:  refreshTokenOutput.Token.AccessToken,
		RefreshToken: refreshTokenOutput.Token.RefreshToken,
	}, nil
}
